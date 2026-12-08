package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/github"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
	"github.com/Pastalikek65/Pastalikek65/internal/readme"
	"github.com/Pastalikek65/Pastalikek65/internal/svg"
)

var expectedSVGFiles = []string{
	"hero-dark.svg",
	"hero-light.svg",
	"telemetry-dark.svg",
	"telemetry-light.svg",
	"architecture-dark.svg",
	"architecture-light.svg",
}

func main() {
	if err := run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "profilegen: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, getenv func(string) string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("profilegen", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		user         string
		assetsDir    string
		readmePath   string
		skipReadme   bool
		inputPath    string
		dumpSnapshot string
		checkMode    bool
		verifyOnly   bool
	)

	fs.StringVar(&user, "user", "Pastalikek65", "GitHub username to fetch in live mode")
	fs.StringVar(&assetsDir, "assets", "assets", "Output directory for generated SVGs")
	fs.StringVar(&readmePath, "readme", "README.md", "Path to README.md to update in place (empty to skip)")
	fs.BoolVar(&skipReadme, "skip-readme", false, "Skip reading or modifying README.md")
	fs.StringVar(&inputPath, "input", "", "Path to canonical Snapshot JSON fixture (offline deterministic mode)")
	fs.StringVar(&dumpSnapshot, "dump-snapshot", "", "Optional path to write fetched Snapshot JSON")
	fs.BoolVar(&checkMode, "check", false, "Verify generated outputs match files on disk; exit non-zero on drift")
	fs.BoolVar(&verifyOnly, "verify-only", false, "Validate XML & GitHub SVG sanitizer rules on existing assets/*.svg")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if verifyOnly {
		return verifyExistingSVGs(assetsDir, stdout)
	}

	snap, err := loadSnapshot(user, inputPath, getenv)
	if err != nil {
		return err
	}

	if dumpSnapshot != "" {
		if err := writeSnapshotJSON(dumpSnapshot, snap); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "dumped snapshot -> %s\n", dumpSnapshot)
	}

	cfg := config.Default()
	metrics := snap.ComputeMetrics(cfg)

	renderedSVGs := map[string][]byte{
		"hero-dark.svg":          svg.RenderHero(metrics, cfg, svg.DarkTheme()),
		"hero-light.svg":         svg.RenderHero(metrics, cfg, svg.LightTheme()),
		"telemetry-dark.svg":     svg.RenderTelemetry(metrics, cfg, svg.DarkTheme()),
		"telemetry-light.svg":    svg.RenderTelemetry(metrics, cfg, svg.LightTheme()),
		"architecture-dark.svg":  svg.RenderArchitecture(metrics, cfg, svg.DarkTheme()),
		"architecture-light.svg": svg.RenderArchitecture(metrics, cfg, svg.LightTheme()),
	}

	// Strictly validate every generated SVG before writing or checking disk.
	for _, name := range expectedSVGFiles {
		if err := svg.Validate(renderedSVGs[name]); err != nil {
			return fmt.Errorf("generated %s failed validation: %w", name, err)
		}
	}

	updateReadme := !skipReadme && strings.TrimSpace(readmePath) != ""
	var updatedReadme []byte
	if updateReadme {
		rawReadme, err := os.ReadFile(readmePath)
		if err != nil {
			return fmt.Errorf("read %s: %w", readmePath, err)
		}
		rendered, err := readme.UpdateAll(string(rawReadme), metrics, cfg)
		if err != nil {
			return fmt.Errorf("update %s markers: %w", readmePath, err)
		}
		updatedReadme = []byte(rendered)
	}

	if checkMode {
		return checkOutputs(assetsDir, renderedSVGs, updateReadme, readmePath, updatedReadme, stdout)
	}

	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return fmt.Errorf("create assets dir %s: %w", assetsDir, err)
	}
	for _, name := range expectedSVGFiles {
		target := filepath.Join(assetsDir, name)
		if err := os.WriteFile(target, renderedSVGs[name], 0o644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	if updateReadme {
		if err := os.WriteFile(readmePath, updatedReadme, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", readmePath, err)
		}
	}

	fmt.Fprintf(
		stdout,
		"generated %d SVGs in %s (repos=%d, contribs_1y=%d, upstream_prs=%d, releases=%d, active_90d=%d, rev=%s)\n",
		len(expectedSVGFiles),
		assetsDir,
		metrics.SourceRepoCount,
		metrics.TotalContributions,
		metrics.UpstreamMergedCount,
		metrics.TotalReleases,
		metrics.ActiveRepos90d,
		metrics.DataRevisionDate,
	)
	return nil
}

func loadSnapshot(user, inputPath string, getenv func(string) string) (model.Snapshot, error) {
	if strings.TrimSpace(inputPath) != "" {
		raw, err := os.ReadFile(inputPath)
		if err != nil {
			return model.Snapshot{}, fmt.Errorf("read input snapshot %s: %w", inputPath, err)
		}
		var snap model.Snapshot
		if err := json.Unmarshal(raw, &snap); err != nil {
			return model.Snapshot{}, fmt.Errorf("parse input snapshot %s: %w", inputPath, err)
		}
		return snap, nil
	}

	token := strings.TrimSpace(getenv("GITHUB_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(getenv("GH_TOKEN"))
	}
	if token == "" {
		return model.Snapshot{}, errors.New("GITHUB_TOKEN (or GH_TOKEN) is unset; set a token for live mode or pass -input <snapshot.json>")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client := github.NewClient(token)
	return client.FetchSnapshot(ctx, user)
}

func writeSnapshotJSON(path string, snap model.Snapshot) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create snapshot dir %s: %w", dir, err)
		}
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal snapshot: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write snapshot %s: %w", path, err)
	}
	return nil
}

func verifyExistingSVGs(assetsDir string, stdout io.Writer) error {
	entries, err := os.ReadDir(assetsDir)
	if err != nil {
		return fmt.Errorf("read assets dir %s: %w", assetsDir, err)
	}

	seen := make(map[string]bool)
	svgFiles := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".svg") {
			continue
		}
		seen[e.Name()] = true
		svgFiles = append(svgFiles, e.Name())
	}
	sort.Strings(svgFiles)

	for _, req := range expectedSVGFiles {
		if !seen[req] {
			return fmt.Errorf("missing required SVG asset %s", filepath.Join(assetsDir, req))
		}
	}

	for _, name := range svgFiles {
		p := filepath.Join(assetsDir, name)
		data, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		if err := svg.Validate(data); err != nil {
			return fmt.Errorf("%s failed validation: %w", p, err)
		}
	}

	fmt.Fprintf(stdout, "verified %d SVG assets in %s: strict XML & sanitizer checks passed\n", len(svgFiles), assetsDir)
	return nil
}

func checkOutputs(
	assetsDir string,
	renderedSVGs map[string][]byte,
	checkReadme bool,
	readmePath string,
	renderedReadme []byte,
	stdout io.Writer,
) error {
	var drifted []string

	for _, name := range expectedSVGFiles {
		target := filepath.Join(assetsDir, name)
		onDisk, err := os.ReadFile(target)
		if err != nil {
			drifted = append(drifted, fmt.Sprintf("%s (missing/unreadable: %v)", target, err))
			continue
		}
		if err := svg.Validate(onDisk); err != nil {
			drifted = append(drifted, fmt.Sprintf("%s (invalid SVG: %v)", target, err))
			continue
		}
		if !bytes.Equal(normalizeBytesLF(onDisk), renderedSVGs[name]) {
			drifted = append(drifted, target)
		}
	}

	if checkReadme {
		onDisk, err := os.ReadFile(readmePath)
		if err != nil {
			drifted = append(drifted, fmt.Sprintf("%s (missing/unreadable: %v)", readmePath, err))
		} else if !bytes.Equal(normalizeBytesLF(onDisk), renderedReadme) {
			drifted = append(drifted, readmePath)
		}
	}

	if len(drifted) > 0 {
		return fmt.Errorf("drift detected in %d file(s): %s", len(drifted), strings.Join(drifted, ", "))
	}

	fmt.Fprintf(stdout, "check passed: all generated outputs in %s match disk\n", assetsDir)
	return nil
}

func normalizeBytesLF(b []byte) []byte {
	return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
}
