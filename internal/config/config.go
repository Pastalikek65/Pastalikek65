package config

import "strings"

// ArchNode describes a curated repository node rendered in the architecture SVG.
type ArchNode struct {
	RepoName      string
	Subtitle      string
	Detail        string // Optional secondary micro-line (used on 2-node columns)
	FallbackBadge string
}

// ArchColumn describes one of the 4 ecosystem verticals in the architecture SVG.
type ArchColumn struct {
	Index  string
	Title  string
	Accent string // "emerald", "rust", "go", "indigo"
	Nodes  []ArchNode
}

// Config controls metric aggregation, language filtering, display limits, and
// the curated systems architecture map.
type Config struct {
	DisplayName        string
	Tagline            string
	ExcludedLanguages  map[string]bool
	MaxLanguages       int
	MinLanguagePercent float64
	MaxUpstreamPRs     int
	MaxStackSummary    int
	ArchitectureCols   []ArchColumn
	FoundationPillars  [4]string
}

// Default returns the production configuration for Pastalikek65.
func Default() Config {
	return Config{
		DisplayName: "Pastalikek65",
		Tagline:     "Systems Programming Engineer · Rust · Go · PyO3 · AI Agent Infra",
		ExcludedLanguages: map[string]bool{
			"HTML":             true,
			"CSS":              true,
			"SCSS":             true,
			"Less":             true,
			"TeX":              true,
			"Makefile":         true,
			"Dockerfile":       true,
			"Batchfile":        true,
			"Procfile":         true,
			"Just":             true,
			"Nix":              true,
			"CMake":            true,
			"Jupyter Notebook": true,
			"Markdown":         true,
		},
		MaxLanguages:       5,
		MinLanguagePercent: 1.5,
		MaxUpstreamPRs:     15,
		MaxStackSummary:    5,
		ArchitectureCols: []ArchColumn{
			{
				Index:  "01",
				Title:  "AI AGENT INFRA",
				Accent: "emerald",
				Nodes: []ArchNode{
					{
						RepoName:      "agentwall",
						Subtitle:      "MCP firewall · 0.070ms · Rust",
						Detail:        "277 tests · 4 fuzzers · audit",
						FallbackBadge: "Rust",
					},
					{
						RepoName:      "glassbox",
						Subtitle:      "LLM proxy · breakpoints · TS",
						Detail:        "0 runtime deps · SQLite FTS5",
						FallbackBadge: "TS",
					},
				},
			},
			{
				Index:  "02",
				Title:  "RUST + PYO3",
				Accent: "rust",
				Nodes: []ArchNode{
					{
						RepoName:      "dateoxide",
						Subtitle:      "205-lang dates · 7,200x",
						FallbackBadge: "Rust",
					},
					{
						RepoName:      "phoneoxide",
						Subtitle:      "Zero-ReDoS phone · 77.6x",
						FallbackBadge: "Rust",
					},
					{
						RepoName:      "icaloxide",
						Subtitle:      "RFC 5545 RRULE · 614x",
						FallbackBadge: "Rust",
					},
				},
			},
			{
				Index:  "03",
				Title:  "GO PRIMITIVES",
				Accent: "go",
				Nodes: []ArchNode{
					{
						RepoName:      "goredis",
						Subtitle:      "RESP2/3 · 32-shard · AOF",
						FallbackBadge: "Go",
					},
					{
						RepoName:      "rehearse",
						Subtitle:      "Backup upgrade & rollback",
						FallbackBadge: "Go",
					},
					{
						RepoName:      "docforge",
						Subtitle:      "Single-bin docs · WS reload",
						FallbackBadge: "Go",
					},
				},
			},
			{
				Index:  "04",
				Title:  "GEOAI & EDGE",
				Accent: "indigo",
				Nodes: []ArchNode{
					{
						RepoName:      "zeminrisk",
						Subtitle:      "GeoAI seismic · 2.76ms",
						FallbackBadge: "Py",
					},
					{
						RepoName:      "edgewasm-runtime",
						Subtitle:      "Wasmtime AOT · 0.34ms",
						FallbackBadge: "Rust",
					},
					{
						RepoName:      "txs",
						Subtitle:      "Termux Station · 5-panel TUI",
						FallbackBadge: "Go",
					},
				},
			},
		},
		FoundationPillars: [4]string{
			"ZERO-DEP CORE",
			"ZERO-REDOS / LINEAR-TIME",
			"NATIVE FFI · PyO3 ABI3",
			"LOCAL-FIRST & VERIFIABLE",
		},
	}
}

// IsExcludedLanguage reports whether a GitHub linguist language name should be
// omitted from the code-language byte distribution.
func (c Config) IsExcludedLanguage(lang string) bool {
	if lang == "" {
		return true
	}
	if c.ExcludedLanguages[lang] {
		return true
	}
	for k, v := range c.ExcludedLanguages {
		if v && strings.EqualFold(k, lang) {
			return true
		}
	}
	return false
}

// AbbrevLanguage returns a compact badge/summary abbreviation for common languages.
func AbbrevLanguage(lang string) string {
	switch strings.TrimSpace(lang) {
	case "TypeScript":
		return "TS"
	case "JavaScript":
		return "JS"
	case "Python":
		return "Py"
	case "Shell":
		return "Sh"
	case "Assembly":
		return "Asm"
	default:
		return strings.TrimSpace(lang)
	}
}
