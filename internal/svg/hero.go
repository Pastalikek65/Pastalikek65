package svg

import (
	"fmt"
	"strings"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

// RenderHero generates the 850x220 identity and telemetry ribbon SVG.
func RenderHero(m model.DerivedMetrics, cfg config.Config, t Theme) []byte {
	var b strings.Builder
	b.Grow(6144)

	displayName := truncateRunes(m.DisplayName, 24)
	upperLogin := strings.ToUpper(truncateRunes(m.Login, 20))
	if upperLogin == "" {
		upperLogin = strings.ToUpper(displayName)
	}
	tagline := truncateRunes(cfg.Tagline, 66)
	revDate := m.DataRevisionDate
	if revDate == "" {
		revDate = "N/A"
	}

	titleText := fmt.Sprintf("%s — Systems Programming Engineer", displayName)
	descText := fmt.Sprintf(
		"Live engineering profile for %s: %d public source repositories, %d contributions in the last year, %d merged upstream open-source pull requests, and %d active systems updated in the last 90 days.",
		displayName, m.SourceRepoCount, m.TotalContributions, m.UpstreamMergedCount, m.ActiveRepos90d,
	)

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title desc">`+"\n",
		CanvasWidth, HeroHeight, CanvasWidth, HeroHeight)
	fmt.Fprintf(&b, `  <title id="title">%s</title>`+"\n", escXML(titleText))
	fmt.Fprintf(&b, `  <desc id="desc">%s</desc>`+"\n", escXML(descText))

	b.WriteString("  <defs>\n")
	writeCommonDefs(&b, t, CanvasWidth, HeroHeight)
	b.WriteString(`    <clipPath id="specHeaderClip">` + "\n")
	b.WriteString(`      <rect x="548.5" y="44.5" width="273" height="91" rx="7.5"/>` + "\n")
	b.WriteString(`    </clipPath>` + "\n")
	b.WriteString("  </defs>\n")

	fmt.Fprintf(&b, `  <style>
    .hero-name { font-family: %s; font-size: 27px; font-weight: 700; letter-spacing: -0.4px; fill: %s; }
    .hero-sub { font-family: %s; font-size: 12.5px; font-weight: 500; fill: %s; }
    .sys-hdr { font-family: %s; font-size: 10px; font-weight: 700; letter-spacing: 1.3px; fill: %s; }
    .sys-meta { font-family: %s; font-size: 9px; font-weight: 500; letter-spacing: 0.7px; fill: %s; }
    .pill-txt { font-family: %s; font-size: 9.5px; font-weight: 600; fill: %s; }
    .spec-hdr { font-family: %s; font-size: 9px; font-weight: 700; letter-spacing: 1px; fill: %s; }
    .spec-badge { font-family: %s; font-size: 8.5px; font-weight: 700; letter-spacing: 0.9px; fill: %s; }
    .spec-k { font-family: %s; font-size: 9px; font-weight: 600; letter-spacing: 0.6px; fill: %s; }
    .spec-v { font-family: %s; font-size: 9.5px; font-weight: 500; fill: %s; }
    .spec-state { font-family: %s; font-size: 9.5px; font-weight: 700; letter-spacing: 0.4px; fill: %s; }
    .tile-lbl { font-family: %s; font-size: 8.5px; font-weight: 700; letter-spacing: 0.85px; fill: %s; }
    .tile-val { font-family: %s; font-size: 16.5px; font-weight: 700; letter-spacing: -0.3px; fill: %s; }
    .tile-sub { font-family: %s; font-size: 8.5px; font-weight: 500; fill: %s; }
    @keyframes pulseHalo {
      0%%, 100%% { opacity: 0.14; }
      50%% { opacity: 0.42; }
    }
    @keyframes cursorBlink {
      0%%, 49%% { opacity: 0.95; }
      50%%, 100%% { opacity: 0.12; }
    }
    .pulse-halo { animation: pulseHalo 2.8s ease-in-out infinite; }
    .cursor { animation: cursorBlink 1.15s steps(1, end) infinite; }
    @media (prefers-reduced-motion: reduce) {
      .pulse-halo, .cursor { animation: none; }
    }
  </style>`+"\n",
		fontSans, t.TextPrimary,
		fontSans, t.TextSecondary,
		fontMono, t.TextPrimary,
		fontMono, t.TextMuted,
		fontMono, t.TextPrimary,
		fontMono, t.TextMuted,
		fontMono, t.AccentEmerald,
		fontMono, t.TextMuted,
		fontMono, t.TextPrimary,
		fontMono, t.AccentEmerald,
		fontMono, t.TextMuted,
		fontMono, t.TextPrimary,
		fontMono, t.TextMuted,
	)

	writeBlueprintSubstrate(&b, t, CanvasWidth, HeroHeight)

	// Top hardware calibration bezel rail.
	b.WriteString(`  <g clip-path="url(#frameClip)">` + "\n")
	fmt.Fprintf(&b, `    <rect x="24" y="0.5" width="108" height="2.5" fill="%s"/>`+"\n", t.AccentRust)
	fmt.Fprintf(&b, `    <rect x="136" y="0.5" width="68" height="2.5" fill="%s"/>`+"\n", t.AccentGo)
	fmt.Fprintf(&b, `    <rect x="208" y="0.5" width="40" height="2.5" fill="%s"/>`+"\n", t.AccentEmerald)
	fmt.Fprintf(&b, `    <rect x="252" y="0.5" width="28" height="2.5" fill="%s"/>`+"\n", t.AccentIndigo)
	b.WriteString("  </g>\n")

	// Top telemetry status strip.
	fmt.Fprintf(&b, `  <circle cx="33" cy="27" r="6" fill="%s" class="pulse-halo"/>`+"\n", t.AccentEmerald)
	fmt.Fprintf(&b, `  <circle cx="33" cy="27" r="2.6" fill="%s"/>`+"\n", t.AccentEmerald)
	fmt.Fprintf(&b, `  <text x="45" y="30.5" class="sys-hdr">SYS.PROFILE // %s</text>`+"\n", escXML(upperLogin))
	fmt.Fprintf(&b, `  <text x="822" y="30.5" text-anchor="end" class="sys-meta">ZERO-DEP GO TELEMETRY · REV %s</text>`+"\n", escXML(revDate))

	// Identity lockup (left).
	fmt.Fprintf(&b, `  <text x="28" y="75" class="hero-name">%s</text>`+"\n", escXML(displayName))
	fmt.Fprintf(&b, `  <text x="28" y="98" class="hero-sub">%s</text>`+"\n", escXML(tagline))

	// 4 discipline pills (fixed coordinates, guaranteed zero collision).
	pills := []struct {
		x     int
		w     int
		dot   string
		label string
	}{
		{x: 28, w: 108, dot: t.AccentRust, label: "Rust + PyO3"},
		{x: 144, w: 108, dot: t.AccentGo, label: "Zero-Dep Go"},
		{x: 260, w: 122, dot: t.AccentEmerald, label: "AI Agent Infra"},
		{x: 390, w: 116, dot: t.AccentIndigo, label: "GeoAI &amp; Edge"},
	}
	for _, p := range pills {
		fmt.Fprintf(&b, `  <rect x="%d" y="112" width="%d" height="22" rx="4" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
			p.x, p.w, t.Surface, t.Border)
		fmt.Fprintf(&b, `  <circle cx="%d" cy="123" r="2.7" fill="%s"/>`+"\n", p.x+10, p.dot)
		fmt.Fprintf(&b, `  <text x="%d" y="126.5" class="pill-txt">%s</text>`+"\n", p.x+19, p.label)
	}

	// Right diagnostic KERNEL.SPEC card.
	fmt.Fprintf(&b, `  <rect x="548" y="44" width="274" height="92" rx="8" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
		t.Surface, t.Border)
	fmt.Fprintf(&b, `  <g clip-path="url(#specHeaderClip)">`+"\n")
	fmt.Fprintf(&b, `    <rect x="548" y="44" width="274" height="20" fill="%s"/>`+"\n", t.SurfaceAlt)
	b.WriteString("  </g>\n")
	fmt.Fprintf(&b, `  <line x1="548.5" y1="64" x2="821.5" y2="64" stroke="%s" stroke-width="1"/>`+"\n", t.Divider)
	b.WriteString(`  <text x="558" y="57" class="spec-hdr">KERNEL.SPEC</text>` + "\n")
	b.WriteString(`  <text x="812" y="57" text-anchor="end" class="spec-badge">LOCAL-FIRST</text>` + "\n")

	specRows := []struct {
		y   string
		key string
		val string
	}{
		{y: "78", key: "STACK", val: "Rust · Go · C++ · TS · Py"},
		{y: "92", key: "MODEL", val: "Zero-Dep · Zero-ReDoS"},
		{y: "106", key: "FOCUS", val: "MCP Security · Accelerators"},
	}
	for _, row := range specRows {
		fmt.Fprintf(&b, `  <text x="558" y="%s" class="spec-k">%s</text>`+"\n", row.y, escXML(row.key))
		fmt.Fprintf(&b, `  <text x="610" y="%s" class="spec-v">%s</text>`+"\n", row.y, escXML(row.val))
	}
	b.WriteString(`  <text x="558" y="120" class="spec-k">STATE</text>` + "\n")
	b.WriteString(`  <text x="610" y="120" class="spec-state">ACTIVE // BUILDING</text>` + "\n")
	fmt.Fprintf(&b, `  <rect x="806" y="111.5" width="6" height="9.5" rx="1" fill="%s" class="cursor"/>`+"\n", t.AccentEmerald)

	// Horizontal mid-section divider.
	fmt.Fprintf(&b, `  <line x1="28" y1="146" x2="822" y2="146" stroke="%s" stroke-width="1"/>`+"\n", t.Divider)

	// 4-tile live telemetry ribbon.
	tiles := []struct {
		x      int
		accent string
		label  string
		value  string
		sub    string
	}{
		{
			x:      28,
			accent: t.AccentRust,
			label:  "SOURCE REPOS",
			value:  fmtInt(m.SourceRepoCount),
			sub:    "active non-fork",
		},
		{
			x:      229,
			accent: t.AccentGo,
			label:  "CONTRIBUTIONS (1Y)",
			value:  fmtInt(m.TotalContributions),
			sub:    fmt.Sprintf("%s commits", fmtInt(m.Commits1Y)),
		},
		{
			x:      430,
			accent: t.AccentEmerald,
			label:  "UPSTREAM OSS PRS",
			value:  fmtInt(m.UpstreamMergedCount),
			sub:    fmt.Sprintf("%d upstream repos", m.UpstreamRepoCount),
		},
		{
			x:      631,
			accent: t.AccentIndigo,
			label:  "ACTIVE SYSTEMS",
			value:  fmtInt(m.ActiveRepos90d),
			sub:    "pushed 90d",
		},
	}

	for _, tile := range tiles {
		fmt.Fprintf(&b, `  <rect x="%d" y="156" width="191" height="48" rx="7" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
			tile.x, t.Surface, t.Border)
		fmt.Fprintf(&b, `  <rect x="%d" y="164" width="3" height="32" rx="1.5" fill="%s"/>`+"\n",
			tile.x+1, tile.accent)
		fmt.Fprintf(&b, `  <text x="%d" y="172" class="tile-lbl">%s</text>`+"\n",
			tile.x+14, escXML(tile.label))
		fmt.Fprintf(&b, `  <text x="%d" y="195" class="tile-val">%s</text>`+"\n",
			tile.x+14, escXML(tile.value))
		fmt.Fprintf(&b, `  <text x="%d" y="194" text-anchor="end" class="tile-sub">%s</text>`+"\n",
			tile.x+180, escXML(truncateRunes(tile.sub, 18)))
	}

	b.WriteString("</svg>\n")
	return []byte(b.String())
}
