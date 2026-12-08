package model

import (
	"testing"
	"time"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
)

func TestComputeMetricsExcludesProfileRepoAndMarkup(t *testing.T) {
	t1 := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	tOld := time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC)

	snap := Snapshot{
		SchemaVersion: SchemaVersion,
		User: UserProfile{
			Login: "Pastalikek65",
			Name:  "Pastalikek65",
		},
		Contributions: ContribStats{
			Total1Y:          558,
			Commits1Y:        438,
			LatestActiveDate: "2026-12-07",
			WeeklyCadence12W: []WeekBucket{
				{WeekStart: "2026-11-29", Count: 2},
				{WeekStart: "2026-12-06", Count: 94},
			},
		},
		Repositories: []Repository{
			{
				// Profile meta-repo: must be excluded from counts, bytes, and revision date.
				Name:            "Pastalikek65",
				PrimaryLanguage: "Go",
				Languages:       []LanguageSlice{{Name: "Go", Bytes: 999999}},
				Stars:           50,
				ReleaseCount:    5,
				PushedAt:        time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
			},
			{
				// Archived repo: must be excluded.
				Name:            "old-experiment",
				IsArchived:      true,
				PrimaryLanguage: "Rust",
				Languages:       []LanguageSlice{{Name: "Rust", Bytes: 500000}},
				PushedAt:        t1,
			},
			{
				Name:            "agentwall",
				PrimaryLanguage: "Rust",
				Languages: []LanguageSlice{
					{Name: "Rust", Bytes: 100000},
					{Name: "HTML", Bytes: 50000}, // excluded markup
					{Name: "CSS", Bytes: 25000},  // excluded markup
				},
				Stars:        3,
				ReleaseCount: 1,
				PushedAt:     t1,
			},
			{
				Name:            "goredis",
				PrimaryLanguage: "Go",
				Languages: []LanguageSlice{
					{Name: "Go", Bytes: 80000},
					{Name: "Makefile", Bytes: 10000}, // excluded
				},
				Stars:        1,
				ReleaseCount: 2,
				PushedAt:     tOld,
			},
		},
		UpstreamPRs: UpstreamPRs{
			TotalMerged: 2,
			Items: []PullRequest{
				{RepoWithOwner: "Pastalikek65/goredis", Number: 99, Title: "self PR should be ignored", MergedAt: t1},
				{RepoWithOwner: "rclone/rclone", RepoStars: 61610, Number: 9763, Title: "redact env", MergedAt: tOld},
				{RepoWithOwner: "anacrolix/torrent", RepoStars: 6145, Number: 1075, Title: "socks5", MergedAt: t1},
			},
		},
	}

	m := snap.ComputeMetrics(config.Default())

	if m.SourceRepoCount != 2 {
		t.Fatalf("SourceRepoCount = %d, want 2", m.SourceRepoCount)
	}
	if m.DataRevisionDate != "2026-12-07" {
		t.Fatalf("DataRevisionDate = %q, want 2026-12-07 (must ignore profile meta-repo push)", m.DataRevisionDate)
	}
	if m.ActiveRepos90d != 1 {
		t.Fatalf("ActiveRepos90d = %d, want 1", m.ActiveRepos90d)
	}
	if m.TotalStars != 4 {
		t.Fatalf("TotalStars = %d, want 4", m.TotalStars)
	}
	if m.TotalReleases != 3 {
		t.Fatalf("TotalReleases = %d, want 3", m.TotalReleases)
	}
	if m.TotalCodeBytes != 180000 {
		t.Fatalf("TotalCodeBytes = %d, want 180000", m.TotalCodeBytes)
	}
	if len(m.LanguageStats) != 2 || m.LanguageStats[0].Name != "Rust" || m.LanguageStats[1].Name != "Go" {
		t.Fatalf("unexpected LanguageStats: %+v", m.LanguageStats)
	}
	if len(m.Cadence12W) != 12 || m.Cadence12W[10].Count != 2 || m.Cadence12W[11].Count != 94 {
		t.Fatalf("unexpected Cadence12W: %+v", m.Cadence12W)
	}
	if m.PeakWeek != 94 {
		t.Fatalf("PeakWeek = %d, want 94", m.PeakWeek)
	}
	if len(m.SortedUpstreamPRs) != 2 || m.SortedUpstreamPRs[0].RepoWithOwner != "rclone/rclone" {
		t.Fatalf("unexpected SortedUpstreamPRs: %+v", m.SortedUpstreamPRs)
	}
	if m.UpstreamRepoCount != 2 {
		t.Fatalf("UpstreamRepoCount = %d, want 2", m.UpstreamRepoCount)
	}
}

func TestComputeMetricsEmptySnapshot(t *testing.T) {
	m := (Snapshot{}).ComputeMetrics(config.Default())
	if m.DataRevisionDate != "N/A" {
		t.Fatalf("DataRevisionDate = %q, want N/A", m.DataRevisionDate)
	}
	if len(m.Cadence12W) != 12 {
		t.Fatalf("len(Cadence12W) = %d, want 12", len(m.Cadence12W))
	}
	if m.SourceRepoCount != 0 || m.TotalCodeBytes != 0 || m.PeakWeek != 0 {
		t.Fatalf("expected all zero counts on empty snapshot, got %+v", m)
	}
}
