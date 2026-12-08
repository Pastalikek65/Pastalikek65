package model

import (
	"sort"
	"strings"
	"time"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
)

// SchemaVersion identifies the canonical snapshot JSON wire format.
const SchemaVersion = "1.0"

// Snapshot is the complete, deterministic input consumed by SVG and README renderers.
type Snapshot struct {
	SchemaVersion string       `json:"schema_version"`
	User          UserProfile  `json:"user"`
	Contributions ContribStats `json:"contributions"`
	Repositories  []Repository `json:"repositories"`
	UpstreamPRs   UpstreamPRs  `json:"upstream_prs"`
}

// UserProfile holds public account identity metadata.
type UserProfile struct {
	Login      string `json:"login"`
	Name       string `json:"name"`
	Bio        string `json:"bio"`
	Location   string `json:"location"`
	WebsiteURL string `json:"website_url"`
	Followers  int    `json:"followers"`
}

// ContribStats summarizes 12-month contribution counts and weekly cadence.
type ContribStats struct {
	Total1Y          int          `json:"total_1y"`
	Commits1Y        int          `json:"commits_1y"`
	PRs1Y            int          `json:"prs_1y"`
	Reviews1Y        int          `json:"reviews_1y"`
	Issues1Y         int          `json:"issues_1y"`
	WeeklyCadence12W []WeekBucket `json:"weekly_cadence_12w"`
	LatestActiveDate string       `json:"latest_active_date"`
}

// WeekBucket is one Sunday-anchored week in the 12-week contribution cadence.
type WeekBucket struct {
	WeekStart string `json:"week_start"`
	Count     int    `json:"count"`
}

// Repository holds public non-fork repository metadata and language byte counts.
type Repository struct {
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	URL             string          `json:"url"`
	HomepageURL     string          `json:"homepage_url"`
	Stars           int             `json:"stars"`
	Forks           int             `json:"forks"`
	IsArchived      bool            `json:"is_archived"`
	PrimaryLanguage string          `json:"primary_language"`
	Languages       []LanguageSlice `json:"languages"`
	LatestRelease   string          `json:"latest_release"`
	ReleaseCount    int             `json:"release_count"`
	Topics          []string        `json:"topics"`
	PushedAt        time.Time       `json:"pushed_at"`
}

// LanguageSlice is a single language edge reported by GitHub Linguist.
type LanguageSlice struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// UpstreamPRs holds merged pull requests authored outside the user's own account.
type UpstreamPRs struct {
	TotalMerged int           `json:"total_merged"`
	Items       []PullRequest `json:"items"`
}

// PullRequest describes one merged upstream open-source pull request.
type PullRequest struct {
	RepoWithOwner string    `json:"repo_with_owner"`
	RepoURL       string    `json:"repo_url"`
	RepoStars     int       `json:"repo_stars"`
	Number        int       `json:"number"`
	Title         string    `json:"title"`
	URL           string    `json:"url"`
	MergedAt      time.Time `json:"merged_at"`
}

// LanguageStat is an aggregated byte-weighted programming language entry.
type LanguageStat struct {
	Name    string
	Bytes   int64
	Percent float64
}

// StackCount counts source repositories sharing a primary language.
type StackCount struct {
	Name  string
	Count int
}

// DerivedMetrics holds deterministic metrics computed purely from a Snapshot.
type DerivedMetrics struct {
	Login               string
	DisplayName         string
	SourceRepoCount     int
	ActiveRepos90d      int
	TotalStars          int
	TotalForks          int
	TotalReleases       int
	TotalContributions  int
	Commits1Y           int
	UpstreamMergedCount int
	UpstreamRepoCount   int
	TotalCodeBytes      int64
	AnalyzedRepoCount   int
	LanguageStats       []LanguageStat
	StackRepoCounts     []StackCount
	Cadence12W          []WeekBucket
	PeakWeek            int
	AvgWeek             float64
	DataRevisionTime    time.Time
	DataRevisionDate    string
	SortedSourceRepos   []Repository
	SortedUpstreamPRs   []PullRequest
	RepoByLowerName     map[string]Repository
}

// ComputeMetrics deterministically aggregates all telemetry and display values
// without referencing wall-clock time.
func (s Snapshot) ComputeMetrics(cfg config.Config) DerivedMetrics {
	login := strings.TrimSpace(s.User.Login)
	displayName := strings.TrimSpace(cfg.DisplayName)
	if displayName == "" {
		displayName = strings.TrimSpace(s.User.Name)
	}
	if displayName == "" {
		displayName = login
	}
	if displayName == "" {
		displayName = "Profile"
	}

	sourceRepos := make([]Repository, 0, len(s.Repositories))
	repoMap := make(map[string]Repository, len(s.Repositories))
	for _, r := range s.Repositories {
		if r.Name != "" {
			repoMap[strings.ToLower(r.Name)] = r
		}
		if r.IsArchived {
			continue
		}
		if login != "" && strings.EqualFold(r.Name, login) {
			continue
		}
		sourceRepos = append(sourceRepos, r)
	}

	// Filter upstream PRs defensively to ensure no self-owned PRs slip in.
	upstreamItems := make([]PullRequest, 0, len(s.UpstreamPRs.Items))
	upstreamRepos := make(map[string]struct{})
	for _, pr := range s.UpstreamPRs.Items {
		if login != "" && isOwnedByLogin(pr.RepoWithOwner, login) {
			continue
		}
		upstreamItems = append(upstreamItems, pr)
		if pr.RepoWithOwner != "" {
			upstreamRepos[strings.ToLower(pr.RepoWithOwner)] = struct{}{}
		}
	}

	// Deterministic data revision timestamp derived strictly from snapshot data
	// (excluding the profile meta-repo to avoid commit-timestamp feedback loops).
	var revTime time.Time
	considerTime := func(t time.Time) {
		if t.IsZero() {
			return
		}
		tu := t.UTC()
		if revTime.IsZero() || tu.After(revTime) {
			revTime = tu
		}
	}

	if d := strings.TrimSpace(s.Contributions.LatestActiveDate); d != "" {
		if parsed, err := time.Parse("2006-01-02", d); err == nil {
			considerTime(parsed)
		}
	}
	for _, w := range s.Contributions.WeeklyCadence12W {
		if w.Count > 0 && strings.TrimSpace(w.WeekStart) != "" {
			if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(w.WeekStart)); err == nil {
				considerTime(parsed)
			}
		}
	}
	for _, r := range sourceRepos {
		considerTime(r.PushedAt)
	}
	for _, pr := range upstreamItems {
		considerTime(pr.MergedAt)
	}

	revDate := "N/A"
	if !revTime.IsZero() {
		revDate = revTime.UTC().Format("2006-01-02")
	}

	var cutoff90d time.Time
	if !revTime.IsZero() {
		cutoff90d = revTime.UTC().AddDate(0, 0, -90)
	}

	var totalStars, totalForks, totalReleases, active90d int
	langBytes := make(map[string]int64)
	stackCounts := make(map[string]int)
	var totalCodeBytes int64
	var analyzedRepos int

	for _, r := range sourceRepos {
		if r.Stars > 0 {
			totalStars += r.Stars
		}
		if r.Forks > 0 {
			totalForks += r.Forks
		}
		if r.ReleaseCount > 0 {
			totalReleases += r.ReleaseCount
		}
		if !cutoff90d.IsZero() && !r.PushedAt.IsZero() && !r.PushedAt.UTC().Before(cutoff90d) {
			active90d++
		}
		if pl := strings.TrimSpace(r.PrimaryLanguage); pl != "" {
			stackCounts[pl]++
		}

		var repoCodeBytes int64
		for _, ls := range r.Languages {
			if ls.Bytes <= 0 || cfg.IsExcludedLanguage(ls.Name) {
				continue
			}
			langBytes[ls.Name] += ls.Bytes
			repoCodeBytes += ls.Bytes
		}
		if repoCodeBytes > 0 {
			totalCodeBytes += repoCodeBytes
			analyzedRepos++
		}
	}

	// Build sorted language breakdown: top MaxLanguages meeting threshold + Other.
	allLangs := make([]LanguageStat, 0, len(langBytes))
	for name, b := range langBytes {
		pct := 0.0
		if totalCodeBytes > 0 {
			pct = float64(b) * 100.0 / float64(totalCodeBytes)
		}
		allLangs = append(allLangs, LanguageStat{
			Name:    name,
			Bytes:   b,
			Percent: pct,
		})
	}
	sort.Slice(allLangs, func(i, j int) bool {
		if allLangs[i].Bytes != allLangs[j].Bytes {
			return allLangs[i].Bytes > allLangs[j].Bytes
		}
		return allLangs[i].Name < allLangs[j].Name
	})

	maxLangs := cfg.MaxLanguages
	if maxLangs <= 0 {
		maxLangs = 5
	}
	minPct := cfg.MinLanguagePercent

	var langStats []LanguageStat
	var otherBytes int64
	for idx, ls := range allLangs {
		if len(langStats) < maxLangs && (idx == 0 || ls.Percent >= minPct) {
			langStats = append(langStats, ls)
		} else {
			otherBytes += ls.Bytes
		}
	}
	if otherBytes > 0 && totalCodeBytes > 0 {
		langStats = append(langStats, LanguageStat{
			Name:    "Other",
			Bytes:   otherBytes,
			Percent: float64(otherBytes) * 100.0 / float64(totalCodeBytes),
		})
	}

	// Primary stack counts sorted deterministically.
	stacks := make([]StackCount, 0, len(stackCounts))
	for name, count := range stackCounts {
		stacks = append(stacks, StackCount{Name: name, Count: count})
	}
	sort.Slice(stacks, func(i, j int) bool {
		if stacks[i].Count != stacks[j].Count {
			return stacks[i].Count > stacks[j].Count
		}
		return stacks[i].Name < stacks[j].Name
	})

	// Normalize weekly cadence to exactly 12 chronological buckets.
	cadence := normalizeCadence12W(s.Contributions.WeeklyCadence12W)
	var peakWk, sumWk int
	for _, w := range cadence {
		c := w.Count
		if c < 0 {
			c = 0
		}
		if c > peakWk {
			peakWk = c
		}
		sumWk += c
	}
	avgWk := float64(sumWk) / 12.0

	// Sort source repos deterministically for README index.
	sortedRepos := make([]Repository, len(sourceRepos))
	copy(sortedRepos, sourceRepos)
	sort.Slice(sortedRepos, func(i, j int) bool {
		if sortedRepos[i].Stars != sortedRepos[j].Stars {
			return sortedRepos[i].Stars > sortedRepos[j].Stars
		}
		if !sortedRepos[i].PushedAt.Equal(sortedRepos[j].PushedAt) {
			return sortedRepos[i].PushedAt.After(sortedRepos[j].PushedAt)
		}
		return strings.ToLower(sortedRepos[i].Name) < strings.ToLower(sortedRepos[j].Name)
	})

	// Sort upstream PRs deterministically by repo prominence then recency.
	sortedPRs := make([]PullRequest, len(upstreamItems))
	copy(sortedPRs, upstreamItems)
	sort.Slice(sortedPRs, func(i, j int) bool {
		if sortedPRs[i].RepoStars != sortedPRs[j].RepoStars {
			return sortedPRs[i].RepoStars > sortedPRs[j].RepoStars
		}
		if !sortedPRs[i].MergedAt.Equal(sortedPRs[j].MergedAt) {
			return sortedPRs[i].MergedAt.After(sortedPRs[j].MergedAt)
		}
		if sortedPRs[i].RepoWithOwner != sortedPRs[j].RepoWithOwner {
			return sortedPRs[i].RepoWithOwner < sortedPRs[j].RepoWithOwner
		}
		return sortedPRs[i].Number > sortedPRs[j].Number
	})

	upstreamMerged := s.UpstreamPRs.TotalMerged
	if len(sortedPRs) > upstreamMerged {
		upstreamMerged = len(sortedPRs)
	}
	if upstreamMerged < 0 {
		upstreamMerged = 0
	}

	totalContribs := s.Contributions.Total1Y
	if totalContribs < 0 {
		totalContribs = 0
	}
	commits1Y := s.Contributions.Commits1Y
	if commits1Y < 0 {
		commits1Y = 0
	}

	return DerivedMetrics{
		Login:               login,
		DisplayName:         displayName,
		SourceRepoCount:     len(sourceRepos),
		ActiveRepos90d:      active90d,
		TotalStars:          totalStars,
		TotalForks:          totalForks,
		TotalReleases:       totalReleases,
		TotalContributions:  totalContribs,
		Commits1Y:           commits1Y,
		UpstreamMergedCount: upstreamMerged,
		UpstreamRepoCount:   len(upstreamRepos),
		TotalCodeBytes:      totalCodeBytes,
		AnalyzedRepoCount:   analyzedRepos,
		LanguageStats:       langStats,
		StackRepoCounts:     stacks,
		Cadence12W:          cadence,
		PeakWeek:            peakWk,
		AvgWeek:             avgWk,
		DataRevisionTime:    revTime,
		DataRevisionDate:    revDate,
		SortedSourceRepos:   sortedRepos,
		SortedUpstreamPRs:   sortedPRs,
		RepoByLowerName:     repoMap,
	}
}

func isOwnedByLogin(repoWithOwner, login string) bool {
	owner, _, ok := strings.Cut(strings.TrimSpace(repoWithOwner), "/")
	if !ok {
		return false
	}
	return strings.EqualFold(owner, strings.TrimSpace(login))
}

func normalizeCadence12W(in []WeekBucket) []WeekBucket {
	out := make([]WeekBucket, 12)
	if len(in) == 0 {
		return out
	}
	if len(in) >= 12 {
		src := in[len(in)-12:]
		for i := 0; i < 12; i++ {
			c := src[i].Count
			if c < 0 {
				c = 0
			}
			out[i] = WeekBucket{
				WeekStart: src[i].WeekStart,
				Count:     c,
			}
		}
		return out
	}
	offset := 12 - len(in)
	for i, w := range in {
		c := w.Count
		if c < 0 {
			c = 0
		}
		out[offset+i] = WeekBucket{
			WeekStart: w.WeekStart,
			Count:     c,
		}
	}
	return out
}
