package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

func writeTestFixture(t *testing.T, dir string) string {
	t.Helper()
	snap := model.Snapshot{
		SchemaVersion: model.SchemaVersion,
		User: model.UserProfile{
			Login: "Pastalikek65",
			Name:  "Pastalikek65",
		},
		Contributions: model.ContribStats{
			Total1Y:          558,
			Commits1Y:        438,
			LatestActiveDate: "2026-12-07",
			WeeklyCadence12W: []model.WeekBucket{
				{WeekStart: "2026-09-20", Count: 2},
				{WeekStart: "2026-09-27", Count: 1},
				{WeekStart: "2026-10-04", Count: 57},
				{WeekStart: "2026-10-11", Count: 40},
				{WeekStart: "2026-10-18", Count: 37},
				{WeekStart: "2026-10-25", Count: 0},
				{WeekStart: "2026-11-01", Count: 1},
				{WeekStart: "2026-11-08", Count: 0},
				{WeekStart: "2026-11-15", Count: 0},
				{WeekStart: "2026-11-22", Count: 63},
				{WeekStart: "2026-11-29", Count: 2},
				{WeekStart: "2026-12-06", Count: 94},
			},
		},
		Repositories: []model.Repository{
			{
				Name:            "agentwall",
				Description:     "Local-first Rust MCP firewall",
				URL:             "https://github.com/Pastalikek65/agentwall",
				PrimaryLanguage: "Rust",
				LatestRelease:   "v0.1.0",
				ReleaseCount:    1,
				PushedAt:        time.Date(2026, 12, 7, 22, 37, 10, 0, time.UTC),
				Languages:       []model.LanguageSlice{{Name: "Rust", Bytes: 1745004}},
			},
			{
				Name:            "goredis",
				Description:     "Zero-dependency Redis-compatible server in Go",
				URL:             "https://github.com/Pastalikek65/goredis",
				PrimaryLanguage: "Go",
				LatestRelease:   "v2.0.1",
				ReleaseCount:    1,
				Stars:           1,
				PushedAt:        time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC),
				Languages:       []model.LanguageSlice{{Name: "Go", Bytes: 541230}},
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
					Title:         "config: redact env var config values in logs",
					URL:           "https://github.com/rclone/rclone/pull/9763",
					MergedAt:      time.Date(2026, 8, 13, 18, 10, 41, 0, time.UTC),
				},
			},
		},
	}

	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	p := filepath.Join(dir, "snapshot.json")
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return p
}

func TestEndToEndOfflinePipelineCheckAndVerify(t *testing.T) {
	tmp := t.TempDir()
	fixture := writeTestFixture(t, tmp)
	assetsDir := filepath.Join(tmp, "assets")
	readmePath := filepath.Join(tmp, "README.md")
	dumpedPath := filepath.Join(tmp, "out", "dump.json")

	initialReadme := `# Pastalikek65

<!-- START:telemetry-summary -->
placeholder
<!-- END:telemetry-summary -->

<!-- START:upstream-prs -->
placeholder
<!-- END:upstream-prs -->

<!-- START:repo-index -->
placeholder
<!-- END:repo-index -->

<!-- START:footer -->
placeholder
<!-- END:footer -->
`
	if err := os.WriteFile(readmePath, []byte(initialReadme), 0o644); err != nil {
		t.Fatalf("write readme: %v", err)
	}

	emptyEnv := func(string) string { return "" }
	var stdout, stderr bytes.Buffer

	// 1. Generate SVGs + README + snapshot dump offline.
	if err := run([]string{
		"-input", fixture,
		"-assets", assetsDir,
		"-readme", readmePath,
		"-dump-snapshot", dumpedPath,
	}, emptyEnv, &stdout, &stderr); err != nil {
		t.Fatalf("generate run failed: %v (stderr=%s)", err, stderr.String())
	}

	// Verify snapshot dump written cleanly.
	if _, err := os.Stat(dumpedPath); err != nil {
		t.Fatalf("dumped snapshot missing: %v", err)
	}

	// 2. Verify -verify-only passes on all 6 SVGs.
	stdout.Reset()
	if err := run([]string{"-verify-only", "-assets", assetsDir}, emptyEnv, &stdout, &stderr); err != nil {
		t.Fatalf("-verify-only failed: %v", err)
	}

	// 3. Verify -check passes (strict determinism / idempotency).
	stdout.Reset()
	if err := run([]string{
		"-input", fixture,
		"-assets", assetsDir,
		"-readme", readmePath,
		"-check",
	}, emptyEnv, &stdout, &stderr); err != nil {
		t.Fatalf("-check failed right after generation: %v", err)
	}

	// 4. Verify -skip-readme leaves README untouched even when modified.
	sentinel := "UNMODIFIED-README"
	if err := os.WriteFile(readmePath, []byte(sentinel), 0o644); err != nil {
		t.Fatalf("write sentinel readme: %v", err)
	}
	if err := run([]string{
		"-input", fixture,
		"-assets", assetsDir,
		"-readme", readmePath,
		"-skip-readme",
	}, emptyEnv, &stdout, &stderr); err != nil {
		t.Fatalf("-skip-readme run failed: %v", err)
	}
	gotReadme, _ := os.ReadFile(readmePath)
	if string(gotReadme) != sentinel {
		t.Fatalf("-skip-readme unexpectedly modified README.md")
	}

	// 5. Verify -check detects drift when an SVG is tampered with.
	tampered := filepath.Join(assetsDir, "hero-dark.svg")
	if err := os.WriteFile(tampered, []byte("<svg/>"), 0o644); err != nil {
		t.Fatalf("tamper svg: %v", err)
	}
	err := run([]string{
		"-input", fixture,
		"-assets", assetsDir,
		"-skip-readme",
		"-check",
	}, emptyEnv, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "drift detected") {
		t.Fatalf("expected drift error from -check, got: %v", err)
	}
}

func TestLiveModeRequiresToken(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-skip-readme"}, func(string) string { return "" }, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "GITHUB_TOKEN") {
		t.Fatalf("expected missing GITHUB_TOKEN error, got: %v", err)
	}
}
