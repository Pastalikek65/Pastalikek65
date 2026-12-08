package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

const (
	defaultEndpoint   = "https://api.github.com/graphql"
	defaultTimeout    = 20 * time.Second
	maxResponseBytes  = 10 << 20 // 10 MiB hard ceiling
	defaultMaxPages   = 10
	defaultPRMaxPages = 5
	userAgent         = "Pastalikek65-profilegen/1.0"
)

// Client is a zero-dependency GitHub GraphQL v4 client.
type Client struct {
	BaseURL     string
	Token       string
	HTTPClient  *http.Client
	RetryDelays []time.Duration
	MaxPages    int
}

// NewClient constructs a GitHub GraphQL client authenticated with token.
func NewClient(token string) *Client {
	return &Client{
		BaseURL:     defaultEndpoint,
		Token:       strings.TrimSpace(token),
		HTTPClient:  &http.Client{Timeout: defaultTimeout},
		RetryDelays: []time.Duration{500 * time.Millisecond, 1500 * time.Millisecond, 3000 * time.Millisecond},
		MaxPages:    defaultMaxPages,
	}
}

const profileAndReposQuery = `
query($login: String!, $cursor: String) {
  user(login: $login) {
    login
    name
    bio
    location
    websiteUrl
    followers {
      totalCount
    }
    contributionsCollection {
      totalCommitContributions
      totalPullRequestContributions
      totalPullRequestReviewContributions
      totalIssueContributions
      contributionCalendar {
        totalContributions
        weeks {
          firstDay
          contributionDays {
            date
            contributionCount
          }
        }
      }
    }
    repositories(
      first: 100
      after: $cursor
      privacy: PUBLIC
      isFork: false
      ownerAffiliations: OWNER
      orderBy: { field: PUSHED_AT, direction: DESC }
    ) {
      pageInfo {
        hasNextPage
        endCursor
      }
      nodes {
        name
        description
        url
        homepageUrl
        stargazerCount
        forkCount
        isArchived
        pushedAt
        primaryLanguage {
          name
        }
        languages(first: 15, orderBy: { field: SIZE, direction: DESC }) {
          edges {
            size
            node {
              name
            }
          }
        }
        latestRelease {
          tagName
        }
        releases {
          totalCount
        }
        repositoryTopics(first: 15) {
          nodes {
            topic {
              name
            }
          }
        }
      }
    }
  }
}
`

const reposPageQuery = `
query($login: String!, $cursor: String) {
  user(login: $login) {
    repositories(
      first: 100
      after: $cursor
      privacy: PUBLIC
      isFork: false
      ownerAffiliations: OWNER
      orderBy: { field: PUSHED_AT, direction: DESC }
    ) {
      pageInfo {
        hasNextPage
        endCursor
      }
      nodes {
        name
        description
        url
        homepageUrl
        stargazerCount
        forkCount
        isArchived
        pushedAt
        primaryLanguage {
          name
        }
        languages(first: 15, orderBy: { field: SIZE, direction: DESC }) {
          edges {
            size
            node {
              name
            }
          }
        }
        latestRelease {
          tagName
        }
        releases {
          totalCount
        }
        repositoryTopics(first: 15) {
          nodes {
            topic {
              name
            }
          }
        }
      }
    }
  }
}
`

const upstreamPRsQuery = `
query($searchQuery: String!, $cursor: String) {
  search(query: $searchQuery, type: ISSUE, first: 50, after: $cursor) {
    issueCount
    pageInfo {
      hasNextPage
      endCursor
    }
    nodes {
      ... on PullRequest {
        number
        title
        url
        mergedAt
        repository {
          nameWithOwner
          url
          stargazerCount
        }
      }
    }
  }
}
`

// FetchSnapshot queries GitHub GraphQL for profile metadata, contributions,
// paginated public non-fork repositories, and merged upstream OSS pull requests.
func (c *Client) FetchSnapshot(ctx context.Context, login string) (model.Snapshot, error) {
	login = strings.TrimSpace(login)
	if login == "" {
		return model.Snapshot{}, errors.New("github: login must not be empty")
	}
	if strings.TrimSpace(c.Token) == "" {
		return model.Snapshot{}, errors.New("github: GITHUB_TOKEN or GH_TOKEN is required in live mode")
	}

	maxPages := c.MaxPages
	if maxPages <= 0 {
		maxPages = defaultMaxPages
	}

	snap := model.Snapshot{
		SchemaVersion: model.SchemaVersion,
	}

	var cursor *string
	seenRepos := make(map[string]struct{})

	for page := 0; page < maxPages; page++ {
		query := profileAndReposQuery
		if page > 0 {
			query = reposPageQuery
		}
		vars := map[string]any{
			"login":  login,
			"cursor": cursor,
		}

		var resp profileQueryData
		if err := c.doGraphQL(ctx, query, vars, &resp); err != nil {
			return model.Snapshot{}, fmt.Errorf("fetch profile/repos page %d: %w", page+1, err)
		}
		if resp.User == nil {
			return model.Snapshot{}, fmt.Errorf("github: user %q not found", login)
		}

		if page == 0 {
			snap.User = model.UserProfile{
				Login:      resp.User.Login,
				Name:       resp.User.Name,
				Bio:        resp.User.Bio,
				Location:   resp.User.Location,
				WebsiteURL: resp.User.WebsiteURL,
				Followers:  resp.User.Followers.TotalCount,
			}
			snap.Contributions = extractContributions(resp.User.ContributionsCollection)
		}

		for _, node := range resp.User.Repositories.Nodes {
			if node == nil || node.Name == "" {
				continue
			}
			key := strings.ToLower(node.Name)
			if _, dup := seenRepos[key]; dup {
				continue
			}
			seenRepos[key] = struct{}{}
			snap.Repositories = append(snap.Repositories, convertRepo(node))
		}

		if !resp.User.Repositories.PageInfo.HasNextPage || resp.User.Repositories.PageInfo.EndCursor == "" {
			break
		}
		next := resp.User.Repositories.PageInfo.EndCursor
		cursor = &next
	}

	prs, err := c.fetchUpstreamPRs(ctx, login)
	if err != nil {
		return model.Snapshot{}, err
	}
	snap.UpstreamPRs = prs

	return snap, nil
}

func (c *Client) fetchUpstreamPRs(ctx context.Context, login string) (model.UpstreamPRs, error) {
	// Strictly exclude self-owned repositories via -user:<login>.
	searchQuery := fmt.Sprintf("author:%s type:pr is:merged -user:%s", login, login)

	maxPages := c.MaxPages
	if maxPages <= 0 || maxPages > defaultPRMaxPages {
		maxPages = defaultPRMaxPages
	}

	var out model.UpstreamPRs
	var cursor *string
	seenURLs := make(map[string]struct{})

	for page := 0; page < maxPages; page++ {
		vars := map[string]any{
			"searchQuery": searchQuery,
			"cursor":      cursor,
		}
		var resp prSearchData
		if err := c.doGraphQL(ctx, upstreamPRsQuery, vars, &resp); err != nil {
			return model.UpstreamPRs{}, fmt.Errorf("fetch upstream PRs page %d: %w", page+1, err)
		}
		if page == 0 {
			out.TotalMerged = resp.Search.IssueCount
		}

		for _, node := range resp.Search.Nodes {
			if node.URL == "" || node.Repository == nil || node.Repository.NameWithOwner == "" {
				continue
			}
			if owner, _, ok := strings.Cut(node.Repository.NameWithOwner, "/"); ok && strings.EqualFold(owner, login) {
				continue
			}
			if _, dup := seenURLs[node.URL]; dup {
				continue
			}
			seenURLs[node.URL] = struct{}{}

			var mergedAt time.Time
			if node.MergedAt != "" {
				if parsed, err := time.Parse(time.RFC3339, node.MergedAt); err == nil {
					mergedAt = parsed.UTC()
				}
			}

			out.Items = append(out.Items, model.PullRequest{
				RepoWithOwner: node.Repository.NameWithOwner,
				RepoURL:       node.Repository.URL,
				RepoStars:     node.Repository.StargazerCount,
				Number:        node.Number,
				Title:         strings.TrimSpace(node.Title),
				URL:           node.URL,
				MergedAt:      mergedAt,
			})
		}

		if !resp.Search.PageInfo.HasNextPage || resp.Search.PageInfo.EndCursor == "" {
			break
		}
		next := resp.Search.PageInfo.EndCursor
		cursor = &next
	}

	if len(out.Items) > out.TotalMerged {
		out.TotalMerged = len(out.Items)
	}
	return out, nil
}

func (c *Client) doGraphQL(ctx context.Context, query string, variables map[string]any, dst any) error {
	endpoint := c.BaseURL
	if endpoint == "" {
		endpoint = defaultEndpoint
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	payload, err := json.Marshal(struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}{
		Query:     query,
		Variables: variables,
	})
	if err != nil {
		return fmt.Errorf("marshal graphql request: %w", err)
	}

	delays := c.RetryDelays
	if len(delays) == 0 {
		delays = []time.Duration{500 * time.Millisecond, 1500 * time.Millisecond}
	}
	maxAttempts := len(delays) + 1

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			if err := sleepWithContext(ctx, delays[attempt-1]); err != nil {
				return err
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.Token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)

		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("http request failed: %w", err)
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("read response body: %w", readErr)
			continue
		}
		if int64(len(body)) > maxResponseBytes {
			return fmt.Errorf("graphql response exceeded %d bytes", maxResponseBytes)
		}

		if isRetryableStatus(resp.StatusCode) {
			lastErr = fmt.Errorf("transient github api status %d", resp.StatusCode)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			snippet := strings.TrimSpace(string(body))
			if len(snippet) > 240 {
				snippet = snippet[:240] + "..."
			}
			return fmt.Errorf("github api returned HTTP %d: %s", resp.StatusCode, snippet)
		}

		var envelope struct {
			Data   json.RawMessage `json:"data"`
			Errors []struct {
				Message string `json:"message"`
				Type    string `json:"type"`
			} `json:"errors"`
		}
		if err := json.Unmarshal(body, &envelope); err != nil {
			return fmt.Errorf("decode graphql envelope: %w", err)
		}
		if len(envelope.Errors) > 0 {
			msgs := make([]string, 0, len(envelope.Errors))
			for _, e := range envelope.Errors {
				if e.Type != "" {
					msgs = append(msgs, fmt.Sprintf("[%s] %s", e.Type, e.Message))
				} else {
					msgs = append(msgs, e.Message)
				}
			}
			return fmt.Errorf("github graphql error: %s", strings.Join(msgs, "; "))
		}
		if len(envelope.Data) == 0 || string(envelope.Data) == "null" {
			return errors.New("github graphql returned empty data")
		}
		if err := json.Unmarshal(envelope.Data, dst); err != nil {
			return fmt.Errorf("decode graphql data: %w", err)
		}
		return nil
	}

	return fmt.Errorf("github graphql failed after %d attempts: %w", maxAttempts, lastErr)
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests ||
		code == http.StatusBadGateway ||
		code == http.StatusServiceUnavailable ||
		code == http.StatusGatewayTimeout
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func extractContributions(cc contributionsCollectionNode) model.ContribStats {
	stats := model.ContribStats{
		Total1Y:   cc.ContributionCalendar.TotalContributions,
		Commits1Y: cc.TotalCommitContributions,
		PRs1Y:     cc.TotalPullRequestContributions,
		Reviews1Y: cc.TotalPullRequestReviewContributions,
		Issues1Y:  cc.TotalIssueContributions,
	}

	weeks := cc.ContributionCalendar.Weeks
	var latestActive string
	allBuckets := make([]model.WeekBucket, 0, len(weeks))

	for _, w := range weeks {
		sum := 0
		for _, d := range w.ContributionDays {
			if d.ContributionCount > 0 {
				sum += d.ContributionCount
				if d.Date > latestActive {
					latestActive = d.Date
				}
			}
		}
		allBuckets = append(allBuckets, model.WeekBucket{
			WeekStart: w.FirstDay,
			Count:     sum,
		})
	}

	if len(allBuckets) > 12 {
		allBuckets = allBuckets[len(allBuckets)-12:]
	}
	stats.WeeklyCadence12W = allBuckets
	stats.LatestActiveDate = latestActive
	return stats
}

func convertRepo(n *repoNode) model.Repository {
	var pushedAt time.Time
	if n.PushedAt != "" {
		if parsed, err := time.Parse(time.RFC3339, n.PushedAt); err == nil {
			pushedAt = parsed.UTC()
		}
	}

	primaryLang := ""
	if n.PrimaryLanguage != nil {
		primaryLang = n.PrimaryLanguage.Name
	}

	latestRel := ""
	if n.LatestRelease != nil {
		latestRel = n.LatestRelease.TagName
	}

	langs := make([]model.LanguageSlice, 0, len(n.Languages.Edges))
	for _, edge := range n.Languages.Edges {
		if edge.Node.Name == "" || edge.Size <= 0 {
			continue
		}
		langs = append(langs, model.LanguageSlice{
			Name:  edge.Node.Name,
			Bytes: edge.Size,
		})
	}

	topics := make([]string, 0, len(n.RepositoryTopics.Nodes))
	for _, tn := range n.RepositoryTopics.Nodes {
		if tn.Topic.Name != "" {
			topics = append(topics, tn.Topic.Name)
		}
	}

	return model.Repository{
		Name:            n.Name,
		Description:     strings.TrimSpace(n.Description),
		URL:             n.URL,
		HomepageURL:     strings.TrimSpace(n.HomepageURL),
		Stars:           n.StargazerCount,
		Forks:           n.ForkCount,
		IsArchived:      n.IsArchived,
		PrimaryLanguage: primaryLang,
		Languages:       langs,
		LatestRelease:   latestRel,
		ReleaseCount:    n.Releases.TotalCount,
		Topics:          topics,
		PushedAt:        pushedAt,
	}
}

// GraphQL response wire types.

type profileQueryData struct {
	User *userNode `json:"user"`
}

type userNode struct {
	Login                   string                      `json:"login"`
	Name                    string                      `json:"name"`
	Bio                     string                      `json:"bio"`
	Location                string                      `json:"location"`
	WebsiteURL              string                      `json:"websiteUrl"`
	Followers               countNode                   `json:"followers"`
	ContributionsCollection contributionsCollectionNode `json:"contributionsCollection"`
	Repositories            repoConnection              `json:"repositories"`
}

type countNode struct {
	TotalCount int `json:"totalCount"`
}

type contributionsCollectionNode struct {
	TotalCommitContributions            int                      `json:"totalCommitContributions"`
	TotalPullRequestContributions       int                      `json:"totalPullRequestContributions"`
	TotalPullRequestReviewContributions int                      `json:"totalPullRequestReviewContributions"`
	TotalIssueContributions             int                      `json:"totalIssueContributions"`
	ContributionCalendar                contributionCalendarNode `json:"contributionCalendar"`
}

type contributionCalendarNode struct {
	TotalContributions int            `json:"totalContributions"`
	Weeks              []calendarWeek `json:"weeks"`
}

type calendarWeek struct {
	FirstDay         string        `json:"firstDay"`
	ContributionDays []calendarDay `json:"contributionDays"`
}

type calendarDay struct {
	Date              string `json:"date"`
	ContributionCount int    `json:"contributionCount"`
}

type pageInfoNode struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type repoConnection struct {
	PageInfo pageInfoNode `json:"pageInfo"`
	Nodes    []*repoNode  `json:"nodes"`
}

type repoNode struct {
	Name             string               `json:"name"`
	Description      string               `json:"description"`
	URL              string               `json:"url"`
	HomepageURL      string               `json:"homepageUrl"`
	StargazerCount   int                  `json:"stargazerCount"`
	ForkCount        int                  `json:"forkCount"`
	IsArchived       bool                 `json:"isArchived"`
	PushedAt         string               `json:"pushedAt"`
	PrimaryLanguage  *namedNode           `json:"primaryLanguage"`
	Languages        languageConnection   `json:"languages"`
	LatestRelease    *releaseTagNode      `json:"latestRelease"`
	Releases         countNode            `json:"releases"`
	RepositoryTopics repoTopicsConnection `json:"repositoryTopics"`
}

type namedNode struct {
	Name string `json:"name"`
}

type languageConnection struct {
	Edges []struct {
		Size int64     `json:"size"`
		Node namedNode `json:"node"`
	} `json:"edges"`
}

type releaseTagNode struct {
	TagName string `json:"tagName"`
}

type repoTopicsConnection struct {
	Nodes []struct {
		Topic namedNode `json:"topic"`
	} `json:"nodes"`
}

type prSearchData struct {
	Search struct {
		IssueCount int          `json:"issueCount"`
		PageInfo   pageInfoNode `json:"pageInfo"`
		Nodes      []struct {
			Number     int    `json:"number"`
			Title      string `json:"title"`
			URL        string `json:"url"`
			MergedAt   string `json:"mergedAt"`
			Repository *struct {
				NameWithOwner  string `json:"nameWithOwner"`
				URL            string `json:"url"`
				StargazerCount int    `json:"stargazerCount"`
			} `json:"repository"`
		} `json:"nodes"`
	} `json:"search"`
}
