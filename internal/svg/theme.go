package svg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	CanvasWidth = 850
	HeroHeight  = 220
	TeleHeight  = 260
	ArchHeight  = 240

	fontSans = "-apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif"
	fontMono = "'JetBrains Mono', 'SFMono-Regular', ui-monospace, 'Cascadia Code', Consolas, 'Liberation Mono', Menlo, monospace"
)

// Theme holds concrete resolved hex colors for a single SVG output variant.
type Theme struct {
	Name           string
	BgTop          string
	BgBottom       string
	Surface        string
	SurfaceAlt     string
	GridLine       string
	GridOpacity    string
	GridDot        string
	GridDotOpacity string
	Border         string
	Divider        string
	Bracket        string
	TextPrimary    string
	TextSecondary  string
	TextMuted      string
	AccentRust     string
	AccentGo       string
	AccentEmerald  string
	AccentIndigo   string
	AccentGold     string
	AccentTeal     string
	AccentViolet   string
	AccentSlate    string
}

// DarkTheme returns the calibrated Obsidian Telemetry palette.
func DarkTheme() Theme {
	return Theme{
		Name:           "dark",
		BgTop:          "#0E141B",
		BgBottom:       "#0A0E13",
		Surface:        "#111822",
		SurfaceAlt:     "#161F2C",
		GridLine:       "#182230",
		GridOpacity:    "0.55",
		GridDot:        "#263549",
		GridDotOpacity: "0.70",
		Border:         "#233042",
		Divider:        "#1B2635",
		Bracket:        "#3B4F6B",
		TextPrimary:    "#ECF2F8",
		TextSecondary:  "#9FB0C3",
		TextMuted:      "#6B7F96",
		AccentRust:     "#E07A47",
		AccentGo:       "#38BDF8",
		AccentEmerald:  "#34D399",
		AccentIndigo:   "#818CF8",
		AccentGold:     "#D4A74A",
		AccentTeal:     "#2DD4BF",
		AccentViolet:   "#A78BFA",
		AccentSlate:    "#64748B",
	}
}

// LightTheme returns the calibrated Drafting Vellum palette.
func LightTheme() Theme {
	return Theme{
		Name:           "light",
		BgTop:          "#FFFFFF",
		BgBottom:       "#F4F7FA",
		Surface:        "#FFFFFF",
		SurfaceAlt:     "#EEF3F8",
		GridLine:       "#E6EDF5",
		GridOpacity:    "0.80",
		GridDot:        "#CBD8E6",
		GridDotOpacity: "0.85",
		Border:         "#CFDCE8",
		Divider:        "#E2E8F0",
		Bracket:        "#94A3B8",
		TextPrimary:    "#0F172A",
		TextSecondary:  "#334155",
		TextMuted:      "#64748B",
		AccentRust:     "#C25624",
		AccentGo:       "#0284C7",
		AccentEmerald:  "#059669",
		AccentIndigo:   "#4F46E5",
		AccentGold:     "#B47B12",
		AccentTeal:     "#0D9488",
		AccentViolet:   "#7C3AED",
		AccentSlate:    "#64748B",
	}
}

// AccentByKey resolves a symbolic vertical accent name to its concrete hex color.
func (t Theme) AccentByKey(key string) string {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "rust":
		return t.AccentRust
	case "go":
		return t.AccentGo
	case "emerald":
		return t.AccentEmerald
	case "indigo":
		return t.AccentIndigo
	case "gold":
		return t.AccentGold
	case "teal":
		return t.AccentTeal
	case "violet":
		return t.AccentViolet
	default:
		return t.AccentSlate
	}
}

// LanguageColor maps a programming language name to a distinct calibrated accent.
func (t Theme) LanguageColor(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "rust":
		return t.AccentRust
	case "go":
		return t.AccentGo
	case "python":
		return t.AccentGold
	case "typescript":
		return t.AccentIndigo
	case "javascript":
		return t.AccentTeal
	case "c++", "c":
		return t.AccentViolet
	case "shell", "bash", "sh":
		return t.AccentEmerald
	default:
		return t.AccentSlate
	}
}

// escXML strictly escapes arbitrary untrusted text for XML element bodies and
// attribute values while stripping illegal XML 1.0 control characters.
func escXML(s string) string {
	clean := stripInvalidXMLRunes(s)
	var buf bytes.Buffer
	buf.Grow(len(clean) + 8)
	_ = xml.EscapeText(&buf, []byte(clean))
	return buf.String()
}

func stripInvalidXMLRunes(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == 0x09 || r == 0x0A || r == 0x0D ||
			(r >= 0x20 && r <= 0xD7FF) ||
			(r >= 0xE000 && r <= 0xFFFD) ||
			(r >= 0x10000 && r <= 0x10FFFF) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// truncateRunes caps s to maxRunes runes cleanly, appending an ellipsis when trimmed.
func truncateRunes(s string, maxRunes int) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	if maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	if maxRunes == 1 {
		return "…"
	}
	runes := []rune(s)
	return strings.TrimRight(string(runes[:maxRunes-1]), " ·-") + "…"
}

// safeFloat replaces NaN or Inf with 0.
func safeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

// clampFloat constrains v to [lo, hi] safely.
func clampFloat(v, lo, hi float64) float64 {
	v = safeFloat(v)
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// fmtCoord formats SVG coordinates cleanly with up to 2 decimals.
func fmtCoord(v float64) string {
	v = safeFloat(v)
	if math.Abs(v-math.Round(v)) < 1e-6 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// fmtInt formats a non-negative integer with thousands separators.
func fmtInt(n int) string {
	if n < 0 {
		return "-" + fmtInt(-n)
	}
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		if len(s) > rem {
			out.WriteByte(',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

// fmtBytes formats a byte count concisely for compact monospace telemetry columns.
func fmtBytes(b int64) string {
	if b <= 0 {
		return "0 B"
	}
	const (
		kb = 1024.0
		mb = 1024.0 * 1024.0
		gb = 1024.0 * 1024.0 * 1024.0
	)
	fb := float64(b)
	switch {
	case fb >= gb:
		return fmt.Sprintf("%.2f GB", fb/gb)
	case fb >= 10*mb:
		return fmt.Sprintf("%.1f MB", fb/mb)
	case fb >= mb:
		return fmt.Sprintf("%.2f MB", fb/mb)
	case fb >= 10*kb:
		return fmt.Sprintf("%.0f KB", fb/kb)
	case fb >= kb:
		return fmt.Sprintf("%.1f KB", fb/kb)
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// writeBlueprintSubstrate emits the shared outer frame, gradient fill, clipped
// 24x24 blueprint grid pattern, and 4 corner registration brackets.
func writeBlueprintSubstrate(b *strings.Builder, t Theme, width, height int) {
	w := float64(width)
	h := float64(height)
	fmt.Fprintf(b, `  <rect x="0.5" y="0.5" width="%s" height="%s" rx="12" fill="url(#bgGrad)"/>`+"\n",
		fmtCoord(w-1), fmtCoord(h-1))
	fmt.Fprintf(b, `  <g clip-path="url(#frameClip)">`+"\n")
	fmt.Fprintf(b, `    <rect x="0" y="0" width="%d" height="%d" fill="url(#gridPattern)"/>`+"\n", width, height)
	fmt.Fprintf(b, `  </g>`+"\n")
	fmt.Fprintf(b, `  <rect x="0.5" y="0.5" width="%s" height="%s" rx="12" fill="none" stroke="%s" stroke-width="1"/>`+"\n",
		fmtCoord(w-1), fmtCoord(h-1), t.Border)

	// Four crisp L-shaped drafting corner registration marks (10px inset, 8px arms).
	fmt.Fprintf(b, `  <g fill="none" stroke="%s" stroke-width="1" stroke-linecap="square" opacity="0.85">`+"\n", t.Bracket)
	fmt.Fprintf(b, `    <path d="M10 18 V10 H18"/>`+"\n")
	fmt.Fprintf(b, `    <path d="M%d 10 H%d V18"/>`+"\n", width-18, width-10)
	fmt.Fprintf(b, `    <path d="M10 %d V%d H18"/>`+"\n", height-18, height-10)
	fmt.Fprintf(b, `    <path d="M%d %d H%d V%d"/>`+"\n", width-18, height-10, width-10, height-18)
	fmt.Fprintf(b, `  </g>`+"\n")
}

func writeCommonDefs(b *strings.Builder, t Theme, width, height int) {
	fmt.Fprintf(b, `    <linearGradient id="bgGrad" x1="0" y1="0" x2="0" y2="1">`+"\n")
	fmt.Fprintf(b, `      <stop offset="0%%" stop-color="%s"/>`+"\n", t.BgTop)
	fmt.Fprintf(b, `      <stop offset="100%%" stop-color="%s"/>`+"\n", t.BgBottom)
	fmt.Fprintf(b, `    </linearGradient>`+"\n")
	fmt.Fprintf(b, `    <clipPath id="frameClip">`+"\n")
	fmt.Fprintf(b, `      <rect x="1" y="1" width="%d" height="%d" rx="11.5"/>`+"\n", width-2, height-2)
	fmt.Fprintf(b, `    </clipPath>`+"\n")
	fmt.Fprintf(b, `    <pattern id="gridPattern" width="24" height="24" patternUnits="userSpaceOnUse">`+"\n")
	fmt.Fprintf(b, `      <path d="M 24 0 L 0 0 0 24" fill="none" stroke="%s" stroke-width="0.6" stroke-opacity="%s"/>`+"\n",
		t.GridLine, t.GridOpacity)
	fmt.Fprintf(b, `      <circle cx="0" cy="0" r="0.85" fill="%s" fill-opacity="%s"/>`+"\n",
		t.GridDot, t.GridDotOpacity)
	fmt.Fprintf(b, `    </pattern>`+"\n")
}
