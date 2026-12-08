package readme

import (
	"strings"
	"testing"
	"time"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

const sampleDoc = `# Header

Static intro text that must remain untouched.

<!-- START:telemetry-summary -->
old summary
<!-- END:telemetry-summary -->

## Upstream
<!-- START:upstream-prs -->
old prs
<!-- END:upstream-prs -->

## Index
<!-- START:repo-index -->
old index
<!-- END:repo-index -->

<!-- START:footer -->
old footer
<!-- END:footer -->
`

func TestUpdateAllIdempotentAndEscapesTables(t *testing.T) {
	cfg := config.Default()
	snap := model.Snapshot{
		User: model.UserProfile{Login: "Pastalikek65"},
		Contributions: model.ContribStats{
			Total1Y:          558,
			Commits1Y:        438,
			LatestActiveDate: "2026-12-07",
		},
		Repositories: []model.Repository{
			{
				Name:            "agentwall",
				URL:             "https://github.com/Pastalikek65/agentwall",
				PrimaryLanguage: "Rust",
				Description:     "Firewall | Policy\nEngine\twith pipes",
				LatestRelease:   "v0.1.0",
				ReleaseCount:    1,
				Stars:           2,
				PushedAt:        time.Date(2026, 12, 7, 22, 0, 0, 0, time.UTC),
			},
		},
		UpstreamPRs: model.UpstreamPRs{
			TotalMerged: 1,
			Items: []model.PullRequest{
				{
					RepoWithOwner: "rclone/rclone",
					RepoURL:       "https://github.com/rclone/rclone",
					RepoStars:     61610,
					Number:        9763,
					Title:         "config: redact | env\nsecrets",
					URL:           "https://github.com/rclone/rclone/pull/9763",
					MergedAt:      time.Date(2026, 8, 13, 18, 10, 41, 0, time.UTC),
				},
			},
		},
	}

	m := snap.ComputeMetrics(cfg)
	out1, err := UpdateAll(sampleDoc, m, cfg)
	if err != nil {
		t.Fatalf("UpdateAll first pass failed: %v", err)
	}
	out2, err := UpdateAll(out1, m, cfg)
	if err != nil {
		t.Fatalf("UpdateAll second pass failed: %v", err)
	}
	if out1 != out2 {
		t.Fatalf("UpdateAll is not idempotent")
	}
	if !strings.Contains(out1, "Static intro text that must remain untouched.") {
		t.Fatalf("UpdateAll modified static content outside markers")
	}
	if !strings.Contains(out1, `redact \| env secrets`) {
		t.Fatalf("expected pipe and newline escaping in PR title, got:\n%s", out1)
	}
	if !strings.Contains(out1, `Firewall \| Policy Engine with pipes`) {
		t.Fatalf("expected pipe and newline escaping in repo description, got:\n%s", out1)
	}
	if !strings.Contains(out1, "-user%3APastalikek65") {
		t.Fatalf("upstream PR search URL must include -user:Pastalikek65, got:\n%s", out1)
	}
}

func TestReplaceSectionErrorCases(t *testing.T) {
	cases := []struct {
		name string
		doc  string
	}{
		{
			name: "missing_start",
			doc:  "<!-- END:footer -->",
		},
		{
			name: "missing_end",
			doc:  "<!-- START:footer -->",
		},
		{
			name: "duplicate_start",
			doc:  "<!-- START:footer --><!-- START:footer --><!-- END:footer -->",
		},
		{
			name: "duplicate_end",
			doc:  "<!-- START:footer --><!-- END:footer --><!-- END:footer -->",
		},
		{
			name: "inverted",
			doc:  "<!-- END:footer --> middle <!-- START:footer -->",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ReplaceSection(tc.doc, "footer", "body"); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
