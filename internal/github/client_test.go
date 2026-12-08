package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFetchSnapshotPaginationAndCadence(t *testing.T) {
	var calls int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-secret-token" {
			t.Errorf("Authorization header = %q, want Bearer test-secret-token", got)
		}

		var body struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		n := atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")

		switch {
		case strings.Contains(body.Query, "contributionsCollection"):
			// Build 15 calendar weeks so we verify only the last 12 are kept.
			weeks := make([]map[string]any, 0, 15)
			base := time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC)
			for i := 0; i < 15; i++ {
				day := base.AddDate(0, 0, i*7).Format("2006-01-02")
				weeks = append(weeks, map[string]any{
					"firstDay": day,
					"contributionDays": []map[string]any{
						{"date": day, "contributionCount": i + 1},
					},
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"user": map[string]any{
						"login":      "Pastalikek65",
						"name":       "Pastalikek65",
						"bio":        "Systems engineer",
						"websiteUrl": "https://pastalikek65.github.io/termux-portfolio/",
						"followers":  map[string]any{"totalCount": 5},
						"contributionsCollection": map[string]any{
							"totalCommitContributions":            438,
							"totalPullRequestContributions":       50,
							"totalPullRequestReviewContributions": 2,
							"totalIssueContributions":             14,
							"contributionCalendar": map[string]any{
								"totalContributions": 558,
								"weeks":              weeks,
							},
						},
						"repositories": map[string]any{
							"pageInfo": map[string]any{"hasNextPage": true, "endCursor": "cursor-2"},
							"nodes": []map[string]any{
								{
									"name":            "agentwall",
									"description":     "Rust MCP firewall",
									"url":             "https://github.com/Pastalikek65/agentwall",
									"stargazerCount":  2,
									"forkCount":       0,
									"isArchived":      false,
									"pushedAt":        "2026-12-07T22:37:10Z",
									"primaryLanguage": map[string]any{"name": "Rust"},
									"languages": map[string]any{
										"edges": []map[string]any{
											{"size": 1745004, "node": map[string]any{"name": "Rust"}},
										},
									},
									"latestRelease":    map[string]any{"tagName": "v0.1.0"},
									"releases":         map[string]any{"totalCount": 1},
									"repositoryTopics": map[string]any{"nodes": []map[string]any{{"topic": map[string]any{"name": "rust"}}}},
								},
							},
						},
					},
				},
			})

		case strings.Contains(body.Query, "repositories("):
			if body.Variables["cursor"] != "cursor-2" {
				t.Errorf("expected cursor-2 on page 2, got %v", body.Variables["cursor"])
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"user": map[string]any{
						"repositories": map[string]any{
							"pageInfo": map[string]any{"hasNextPage": false, "endCursor": ""},
							"nodes": []map[string]any{
								{
									"name":            "goredis",
									"description":     "Zero-dep Redis in Go",
									"url":             "https://github.com/Pastalikek65/goredis",
									"stargazerCount":  1,
									"forkCount":       0,
									"isArchived":      false,
									"pushedAt":        "2026-12-07T18:00:00Z",
									"primaryLanguage": map[string]any{"name": "Go"},
									"languages": map[string]any{
										"edges": []map[string]any{
											{"size": 541230, "node": map[string]any{"name": "Go"}},
										},
									},
									"latestRelease": map[string]any{"tagName": "v2.0.1"},
									"releases":      map[string]any{"totalCount": 1},
								},
							},
						},
					},
				},
			})

		case strings.Contains(body.Query, "search("):
			sq, _ := body.Variables["searchQuery"].(string)
			if !strings.Contains(sq, "-user:Pastalikek65") {
				t.Errorf("search query %q missing -user:Pastalikek65", sq)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"search": map[string]any{
						"issueCount": 2,
						"pageInfo":   map[string]any{"hasNextPage": false, "endCursor": ""},
						"nodes": []map[string]any{
							{
								"number":   9763,
								"title":    "config: redact env var config values in logs",
								"url":      "https://github.com/rclone/rclone/pull/9763",
								"mergedAt": "2026-08-13T18:10:41Z",
								"repository": map[string]any{
									"nameWithOwner":  "rclone/rclone",
									"url":            "https://github.com/rclone/rclone",
									"stargazerCount": 61610,
								},
							},
							{
								"number":   1075,
								"title":    "dialer: add SOCKS5 proxy support",
								"url":      "https://github.com/anacrolix/torrent/pull/1075",
								"mergedAt": "2026-08-31T08:45:53Z",
								"repository": map[string]any{
									"nameWithOwner":  "anacrolix/torrent",
									"url":            "https://github.com/anacrolix/torrent",
									"stargazerCount": 6145,
								},
							},
							// Defensive check: self-repo PR must be dropped.
							{
								"number":   1,
								"title":    "self pr",
								"url":      "https://github.com/Pastalikek65/goredis/pull/1",
								"mergedAt": "2026-12-07T00:00:00Z",
								"repository": map[string]any{
									"nameWithOwner":  "Pastalikek65/goredis",
									"url":            "https://github.com/Pastalikek65/goredis",
									"stargazerCount": 0,
								},
							},
						},
					},
				},
			})

		default:
			t.Fatalf("unexpected query on call %d: %s", n, body.Query)
		}
	}))
	defer srv.Close()

	client := NewClient("test-secret-token")
	client.BaseURL = srv.URL
	client.RetryDelays = []time.Duration{time.Millisecond}

	snap, err := client.FetchSnapshot(context.Background(), "Pastalikek65")
	if err != nil {
		t.Fatalf("FetchSnapshot failed: %v", err)
	}

	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("HTTP calls = %d, want 3 (page1 + page2 + prs)", got)
	}
	if len(snap.Repositories) != 2 {
		t.Fatalf("len(Repositories) = %d, want 2", len(snap.Repositories))
	}
	if len(snap.Contributions.WeeklyCadence12W) != 12 {
		t.Fatalf("len(WeeklyCadence12W) = %d, want 12", len(snap.Contributions.WeeklyCadence12W))
	}
	// Weeks 4..15 had counts 4..15.
	if snap.Contributions.WeeklyCadence12W[0].Count != 4 || snap.Contributions.WeeklyCadence12W[11].Count != 15 {
		t.Fatalf("unexpected cadence window: first=%+v last=%+v",
			snap.Contributions.WeeklyCadence12W[0], snap.Contributions.WeeklyCadence12W[11])
	}
	if snap.Contributions.LatestActiveDate != "2026-12-06" {
		t.Fatalf("LatestActiveDate = %q, want 2026-12-06", snap.Contributions.LatestActiveDate)
	}
	if len(snap.UpstreamPRs.Items) != 2 {
		t.Fatalf("len(UpstreamPRs.Items) = %d, want 2 (self PR filtered)", len(snap.UpstreamPRs.Items))
	}
}

func TestRetryOnTransient503(t *testing.T) {
	var attempts int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprint(w, "upstream overloaded")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"data":{"ok":true}}`)
	}))
	defer srv.Close()

	client := NewClient("token-never-leaked")
	client.BaseURL = srv.URL
	client.RetryDelays = []time.Duration{time.Millisecond, time.Millisecond}

	var out struct {
		OK bool `json:"ok"`
	}
	if err := client.doGraphQL(context.Background(), "query { viewer { login } }", nil, &out); err != nil {
		t.Fatalf("expected retry recovery, got error: %v", err)
	}
	if !out.OK || atomic.LoadInt32(&attempts) != 3 {
		t.Fatalf("expected 3 attempts and ok=true, got attempts=%d ok=%v", attempts, out.OK)
	}
}

func TestGraphQLErrorHandlingAndTokenRedaction(t *testing.T) {
	const secret = "example-bearer-token-do-not-leak"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"errors":[{"type":"FORBIDDEN","message":"Resource not accessible"}]}`)
	}))
	defer srv.Close()

	client := NewClient(secret)
	client.BaseURL = srv.URL
	client.RetryDelays = []time.Duration{time.Millisecond}

	_, err := client.FetchSnapshot(context.Background(), "Pastalikek65")
	if err == nil {
		t.Fatal("expected GraphQL error, got nil")
	}
	if !strings.Contains(err.Error(), "FORBIDDEN") {
		t.Fatalf("expected FORBIDDEN in error, got: %v", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked bearer token: %v", err)
	}
}
