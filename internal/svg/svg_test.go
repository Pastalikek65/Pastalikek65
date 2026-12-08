package svg

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

func sampleSnapshot() model.Snapshot {
	now := time.Date(2026, 12, 7, 20, 0, 0, 0, time.UTC)
	return model.Snapshot{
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
				PrimaryLanguage: "Rust",
				LatestRelease:   "v0.1.0",
				ReleaseCount:    1,
				Stars:           2,
				PushedAt:        now,
				Languages:       []model.LanguageSlice{{Name: "Rust", Bytes: 1745004}},
			},
			{
				Name:            "glassbox",
				PrimaryLanguage: "TypeScript",
				LatestRelease:   "v1.0.0",
				ReleaseCount:    1,
				PushedAt:        now,
				Languages:       []model.LanguageSlice{{Name: "TypeScript", Bytes: 1222185}},
			},
			{
				Name:            "goredis",
				PrimaryLanguage: "Go",
				LatestRelease:   "v2.0.1",
				ReleaseCount:    1,
				PushedAt:        now,
				Languages:       []model.LanguageSlice{{Name: "Go", Bytes: 541230}},
			},
			{
				Name:            "dateoxide",
				PrimaryLanguage: "Rust",
				LatestRelease:   "v0.7.1",
				ReleaseCount:    3,
				PushedAt:        now,
				Languages: []model.LanguageSlice{
					{Name: "Rust", Bytes: 750000},
					{Name: "Python", Bytes: 150000},
				},
			},
			{
				Name:            "zeminrisk",
				PrimaryLanguage: "Python",
				LatestRelease:   "v0.1.0",
				ReleaseCount:    1,
				PushedAt:        now,
				Languages: []model.LanguageSlice{
					{Name: "Python", Bytes: 1000483},
					{Name: "Rust", Bytes: 693370},
					{Name: "TypeScript", Bytes: 673936},
					{Name: "JavaScript", Bytes: 250000},
					{Name: "C++", Bytes: 120000},
					{Name: "Shell", Bytes: 80000},
				},
			},
		},
		UpstreamPRs: model.UpstreamPRs{
			TotalMerged: 11,
			Items: []model.PullRequest{
				{
					RepoWithOwner: "rclone/rclone",
					RepoStars:     61610,
					Number:        9763,
					Title:         "config: redact env var config values in logs",
					URL:           "https://github.com/rclone/rclone/pull/9763",
					MergedAt:      time.Date(2026, 8, 13, 18, 10, 41, 0, time.UTC),
				},
			},
		},
	}
}

func TestRenderAllSixSVGsValidAndDistinctThemes(t *testing.T) {
	cfg := config.Default()
	m := sampleSnapshot().ComputeMetrics(cfg)

	pairs := []struct {
		name  string
		dark  []byte
		light []byte
	}{
		{"hero", RenderHero(m, cfg, DarkTheme()), RenderHero(m, cfg, LightTheme())},
		{"telemetry", RenderTelemetry(m, cfg, DarkTheme()), RenderTelemetry(m, cfg, LightTheme())},
		{"architecture", RenderArchitecture(m, cfg, DarkTheme()), RenderArchitecture(m, cfg, LightTheme())},
	}

	for _, p := range pairs {
		if err := Validate(p.dark); err != nil {
			t.Errorf("%s dark failed validation: %v", p.name, err)
		}
		if err := Validate(p.light); err != nil {
			t.Errorf("%s light failed validation: %v", p.name, err)
		}
		if bytes.Equal(p.dark, p.light) {
			t.Errorf("%s dark and light SVGs are unexpectedly identical", p.name)
		}
		if bytes.Contains(p.dark, []byte("\r\n")) || bytes.Contains(p.light, []byte("\r\n")) {
			t.Errorf("%s contains CRLF line endings; want LF only", p.name)
		}
	}

	// Verify live release tag hydration and painter's order in architecture SVG.
	archDark := string(pairs[2].dark)
	for _, want := range []string{"v0.1.0", "v1.0.0", "v0.7.1", "v2.0.1"} {
		if !strings.Contains(archDark, want) {
			t.Errorf("architecture SVG missing live hydrated tag %q", want)
		}
	}
	barIdx := strings.Index(archDark, `<rect x="24" y="194"`)
	portIdx := strings.Index(archDark, `cy="194"`)
	if barIdx < 0 || portIdx < 0 || portIdx < barIdx {
		t.Errorf("architecture bottom bus port circles (cy=194) must be painted after foundation bar rect (barIdx=%d, portIdx=%d)", barIdx, portIdx)
	}
}

func TestAdversarialInputsPassValidation(t *testing.T) {
	cfg := config.Default()

	cases := []struct {
		name string
		snap model.Snapshot
	}{
		{
			name: "completely_empty",
			snap: model.Snapshot{},
		},
		{
			name: "zero_cadence_and_xml_metachars",
			snap: model.Snapshot{
				User: model.UserProfile{
					Login: `User<script>&"'`,
					Name:  `Evil <Name> & "Quotes" 'Single'`,
				},
				Contributions: model.ContribStats{
					Total1Y:          0,
					WeeklyCadence12W: make([]model.WeekBucket, 12),
				},
				Repositories: []model.Repository{
					{
						Name:            "agentwall",
						PrimaryLanguage: `Rust<&">`,
						LatestRelease:   `v1.0.0-<rc>&"1"`,
						Languages: []model.LanguageSlice{
							{Name: "Rust", Bytes: 10},
							{Name: "Go", Bytes: 9},
							{Name: "Python", Bytes: 8},
							{Name: "TypeScript", Bytes: 7},
							{Name: "JavaScript", Bytes: 6},
							{Name: "C++", Bytes: 5},
							{Name: "C", Bytes: 4},
							{Name: "Shell", Bytes: 3},
							{Name: "Zig", Bytes: 2},
							{Name: "Kotlin", Bytes: 1},
							{Name: "VeryLongLanguageNameBeyondTwelveChars", Bytes: 100},
						},
					},
				},
			},
		},
		{
			name: "single_language_extreme_numbers",
			snap: model.Snapshot{
				User: model.UserProfile{Login: strings.Repeat("a", 120)},
				Contributions: model.ContribStats{
					Total1Y:   123456,
					Commits1Y: 98765,
					WeeklyCadence12W: []model.WeekBucket{
						{WeekStart: "2026-12-06", Count: 5000},
					},
				},
				Repositories: []model.Repository{
					{
						Name:            strings.Repeat("x", 100),
						PrimaryLanguage: "Rust",
						Stars:           99999,
						ReleaseCount:    420,
						Languages:       []model.LanguageSlice{{Name: "Rust", Bytes: 9876543210}},
					},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			localCfg := cfg
			localCfg.DisplayName = tc.snap.User.Name
			m := tc.snap.ComputeMetrics(localCfg)
			for _, theme := range []Theme{DarkTheme(), LightTheme()} {
				if err := Validate(RenderHero(m, localCfg, theme)); err != nil {
					t.Errorf("hero (%s) failed: %v", theme.Name, err)
				}
				if err := Validate(RenderTelemetry(m, localCfg, theme)); err != nil {
					t.Errorf("telemetry (%s) failed: %v", theme.Name, err)
				}
				if err := Validate(RenderArchitecture(m, localCfg, theme)); err != nil {
					t.Errorf("architecture (%s) failed: %v", theme.Name, err)
				}
			}
		})
	}
}

func TestValidatorRejectsUnsafeSVGs(t *testing.T) {
	badCases := []struct {
		name string
		svg  string
	}{
		{
			name: "script_tag",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" role="img" aria-labelledby="t d"><title id="t">T</title><desc id="d">D</desc><script>alert(1)</script></svg>`,
		},
		{
			name: "onload_attr",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" role="img" aria-labelledby="t d" onload="x()"><title id="t">T</title><desc id="d">D</desc></svg>`,
		},
		{
			name: "foreign_object",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" role="img" aria-labelledby="t d"><title id="t">T</title><desc id="d">D</desc><foreignObject/></svg>`,
		},
		{
			name: "css_import",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" role="img" aria-labelledby="t d"><title id="t">T</title><desc id="d">D</desc><style>@import url(https://evil.example/a.css);</style></svg>`,
		},
		{
			name: "filter_element",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" role="img" aria-labelledby="t d"><title id="t">T</title><desc id="d">D</desc><defs><filter id="f"/></defs></svg>`,
		},
		{
			name: "negative_width",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" role="img" aria-labelledby="t d"><title id="t">T</title><desc id="d">D</desc><rect x="0" y="0" width="-5" height="10"/></svg>`,
		},
		{
			name: "keyframes_without_reduced_motion",
			svg:  `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100" role="img" aria-labelledby="t d"><title id="t">T</title><desc id="d">D</desc><style>@keyframes p { 0% { opacity: 0; } 100% { opacity: 1; } }</style></svg>`,
		},
	}

	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := Validate([]byte(tc.svg)); err == nil {
				t.Fatalf("expected validator error for %s, got nil", tc.name)
			}
		})
	}
}
