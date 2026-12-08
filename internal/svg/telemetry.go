package svg

import (
	"fmt"
	"math"
	"strings"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

// RenderTelemetry generates the 850x260 two-panel live engineering telemetry SVG.
func RenderTelemetry(m model.DerivedMetrics, cfg config.Config, t Theme) []byte {
	var b strings.Builder
	b.Grow(8192)

	displayName := truncateRunes(m.DisplayName, 24)
	titleText := fmt.Sprintf("%s — Engineering Telemetry", displayName)
	descText := fmt.Sprintf(
		"Byte-weighted programming language distribution (%s across %d non-fork public source repositories) and 12-week contribution cadence (peak %d/week, average %.1f/week) with %d merged upstream PRs and %d GitHub releases.",
		fmtBytes(m.TotalCodeBytes), m.AnalyzedRepoCount, m.PeakWeek, safeFloat(m.AvgWeek), m.UpstreamMergedCount, m.TotalReleases,
	)

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title desc">`+"\n",
		CanvasWidth, TeleHeight, CanvasWidth, TeleHeight)
	fmt.Fprintf(&b, `  <title id="title">%s</title>`+"\n", escXML(titleText))
	fmt.Fprintf(&b, `  <desc id="desc">%s</desc>`+"\n", escXML(descText))

	b.WriteString("  <defs>\n")
	writeCommonDefs(&b, t, CanvasWidth, TeleHeight)
	b.WriteString(`    <clipPath id="langBarClip">` + "\n")
	b.WriteString(`      <rect x="24" y="67" width="385" height="11" rx="4"/>` + "\n")
	b.WriteString(`    </clipPath>` + "\n")
	fmt.Fprintf(&b, `    <linearGradient id="cadenceAreaGrad" x1="0" y1="0" x2="0" y2="1">`+"\n")
	fmt.Fprintf(&b, `      <stop offset="0%%" stop-color="%s" stop-opacity="0.24"/>`+"\n", t.AccentGo)
	fmt.Fprintf(&b, `      <stop offset="100%%" stop-color="%s" stop-opacity="0.01"/>`+"\n", t.AccentGo)
	b.WriteString("    </linearGradient>\n")
	b.WriteString("  </defs>\n")

	fmt.Fprintf(&b, `  <style>
    .sys-hdr { font-family: %s; font-size: 10px; font-weight: 700; letter-spacing: 1.3px; fill: %s; }
    .sys-meta { font-family: %s; font-size: 8.5px; font-weight: 500; letter-spacing: 0.7px; fill: %s; }
    .panel-hdr { font-family: %s; font-size: 10px; font-weight: 700; letter-spacing: 1.1px; fill: %s; }
    .panel-meta { font-family: %s; font-size: 8.5px; font-weight: 500; letter-spacing: 0.4px; fill: %s; }
    .lang-name { font-family: %s; font-size: 10.5px; font-weight: 700; fill: %s; }
    .lang-pct { font-family: %s; font-size: 10.5px; font-weight: 700; fill: %s; }
    .lang-bytes { font-family: %s; font-size: 9px; font-weight: 500; fill: %s; }
    .stack-lbl { font-family: %s; font-size: 8.5px; font-weight: 700; letter-spacing: 0.6px; fill: %s; }
    .stack-val { font-family: %s; font-size: 9px; font-weight: 500; fill: %s; }
    .axis-txt { font-family: %s; font-size: 8px; font-weight: 500; letter-spacing: 0.3px; fill: %s; }
    .kpi-lbl { font-family: %s; font-size: 8.5px; font-weight: 700; letter-spacing: 0.75px; fill: %s; }
    .kpi-val { font-family: %s; font-size: 14px; font-weight: 700; letter-spacing: -0.2px; }
    .empty-msg { font-family: %s; font-size: 10px; font-weight: 500; fill: %s; }
    @keyframes pulseHalo {
      0%%, 100%% { opacity: 0.14; }
      50%% { opacity: 0.44; }
    }
    .pulse-halo { animation: pulseHalo 2.8s ease-in-out infinite; }
    @media (prefers-reduced-motion: reduce) {
      .pulse-halo { animation: none; }
    }
  </style>`+"\n",
		fontMono, t.TextPrimary,
		fontMono, t.TextMuted,
		fontMono, t.TextPrimary,
		fontMono, t.TextMuted,
		fontMono, t.TextPrimary,
		fontMono, t.TextPrimary,
		fontMono, t.TextMuted,
		fontMono, t.TextMuted,
		fontMono, t.TextSecondary,
		fontMono, t.TextMuted,
		fontMono, t.TextMuted,
		fontMono,
		fontMono, t.TextMuted,
	)

	writeBlueprintSubstrate(&b, t, CanvasWidth, TeleHeight)

	// Top header strip.
	fmt.Fprintf(&b, `  <rect x="24" y="13" width="8" height="8" rx="1.5" fill="%s"/>`+"\n", t.AccentGo)
	b.WriteString(`  <text x="38" y="20.5" class="sys-hdr">SYS // ENGINEERING.TELEMETRY</text>` + "\n")
	b.WriteString(`  <text x="826" y="20.5" text-anchor="end" class="sys-meta">LIVE GITHUB GRAPHQL · NON-FORK PUBLIC SOURCE</text>` + "\n")
	fmt.Fprintf(&b, `  <line x1="24" y1="34" x2="826" y2="34" stroke="%s" stroke-width="1"/>`+"\n", t.Divider)

	// Center vertical divider.
	fmt.Fprintf(&b, `  <line x1="425" y1="44" x2="425" y2="246" stroke="%s" stroke-width="1"/>`+"\n", t.Divider)

	// ================= LEFT PANEL: CODE LANGUAGE MIX =================
	b.WriteString(`  <text x="24" y="56" class="panel-hdr">CODE LANGUAGE MIX</text>` + "\n")
	fmt.Fprintf(&b, `  <text x="409" y="56" text-anchor="end" class="panel-meta">%s · %d REPOS</text>`+"\n",
		escXML(fmtBytes(m.TotalCodeBytes)), m.AnalyzedRepoCount)

	// Stacked horizontal distribution bar.
	fmt.Fprintf(&b, `  <rect x="24" y="67" width="385" height="11" rx="4" fill="%s"/>`+"\n", t.SurfaceAlt)
	if len(m.LanguageStats) > 0 && m.TotalCodeBytes > 0 {
		widths := computeStackedWidths(m.LanguageStats, 385.0, 3.0)
		b.WriteString(`  <g clip-path="url(#langBarClip)">` + "\n")
		curX := 24.0
		for i, ls := range m.LanguageStats {
			segW := widths[i]
			if segW <= 0 {
				continue
			}
			drawW := segW
			if i < len(m.LanguageStats)-1 && segW > 1.5 {
				drawW = segW - 1.5
			}
			fmt.Fprintf(&b, `    <rect x="%s" y="67" width="%s" height="11" fill="%s"/>`+"\n",
				fmtCoord(curX), fmtCoord(clampFloat(drawW, 0.5, 385)), t.LanguageColor(ls.Name))
			curX += segW
		}
		b.WriteString("  </g>\n")
	}

	// Up to 6 breakdown rows.
	if len(m.LanguageStats) == 0 {
		b.WriteString(`  <text x="216" y="150" text-anchor="middle" class="empty-msg">NO CODE LANGUAGE BYTES AVAILABLE</text>` + "\n")
	} else {
		rows := m.LanguageStats
		if len(rows) > 6 {
			rows = rows[:6]
		}
		for i, ls := range rows {
			rowY := 100.0 + float64(i)*21.5
			color := t.LanguageColor(ls.Name)
			pct := clampFloat(ls.Percent, 0, 100)
			fillW := 0.0
			if pct > 0 {
				fillW = clampFloat((pct/100.0)*140.0, 3.0, 140.0)
			}

			fmt.Fprintf(&b, `  <circle cx="30" cy="%s" r="3.4" fill="%s"/>`+"\n", fmtCoord(rowY-3.5), color)
			fmt.Fprintf(&b, `  <text x="42" y="%s" class="lang-name">%s</text>`+"\n",
				fmtCoord(rowY), escXML(truncateRunes(ls.Name, 11)))
			fmt.Fprintf(&b, `  <rect x="138" y="%s" width="140" height="6" rx="3" fill="%s"/>`+"\n",
				fmtCoord(rowY-6.5), t.SurfaceAlt)
			if fillW > 0 {
				fmt.Fprintf(&b, `  <rect x="138" y="%s" width="%s" height="6" rx="3" fill="%s"/>`+"\n",
					fmtCoord(rowY-6.5), fmtCoord(fillW), color)
			}
			fmt.Fprintf(&b, `  <text x="338" y="%s" text-anchor="end" class="lang-pct">%.1f%%</text>`+"\n",
				fmtCoord(rowY), pct)
			fmt.Fprintf(&b, `  <text x="409" y="%s" text-anchor="end" class="lang-bytes">%s</text>`+"\n",
				fmtCoord(rowY), escXML(fmtBytes(ls.Bytes)))
		}
	}

	// Bottom primary-stack repository count strip.
	fmt.Fprintf(&b, `  <line x1="24" y1="222" x2="409" y2="222" stroke="%s" stroke-width="1"/>`+"\n", t.Divider)
	b.WriteString(`  <text x="24" y="240" class="stack-lbl">PRIMARY STACK</text>` + "\n")
	stackSummary := formatStackCounts(m.StackRepoCounts, cfg.MaxStackSummary)
	fmt.Fprintf(&b, `  <text x="409" y="240" text-anchor="end" class="stack-val">%s</text>`+"\n",
		escXML(truncateRunes(stackSummary, 44)))

	// ================= RIGHT PANEL: 12-WEEK CADENCE =================
	b.WriteString(`  <text x="441" y="56" class="panel-hdr">12-WEEK CADENCE</text>` + "\n")
	fmt.Fprintf(&b, `  <text x="826" y="56" text-anchor="end" class="panel-meta">PEAK %d/WK · AVG %.1f/WK</text>`+"\n",
		m.PeakWeek, safeFloat(m.AvgWeek))

	// Chart frame.
	fmt.Fprintf(&b, `  <rect x="441" y="67" width="385" height="92" rx="6" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
		t.Surface, t.Border)

	scaleMax := niceScaleMax(m.PeakWeek)
	midTick := scaleMax / 2
	const (
		plotX0   = 472.0
		plotStep = 30.0
		plotYTop = 81.0
		plotYBot = 141.0
		plotH    = plotYBot - plotYTop
	)

	// Reference dashed grid lines and Y-axis tick labels.
	refYs := []struct {
		y     float64
		label string
	}{
		{y: plotYTop, label: fmtInt(scaleMax)},
		{y: (plotYTop + plotYBot) / 2.0, label: fmtInt(midTick)},
		{y: plotYBot, label: "0"},
	}
	for _, ref := range refYs {
		fmt.Fprintf(&b, `  <line x1="468" y1="%s" x2="812" y2="%s" stroke="%s" stroke-width="1" stroke-dasharray="2 3"/>`+"\n",
			fmtCoord(ref.y), fmtCoord(ref.y), t.Divider)
		fmt.Fprintf(&b, `  <text x="462" y="%s" text-anchor="end" class="axis-txt">%s</text>`+"\n",
			fmtCoord(ref.y+3), escXML(ref.label))
	}

	cadence := m.Cadence12W
	if len(cadence) != 12 {
		tmp := make([]model.WeekBucket, 12)
		copy(tmp, cadence)
		cadence = tmp
	}

	type pt struct{ x, y float64 }
	pts := make([]pt, 12)
	for i := 0; i < 12; i++ {
		c := cadence[i].Count
		if c < 0 {
			c = 0
		}
		ratio := clampFloat(float64(c)/float64(scaleMax), 0, 1)
		cx := plotX0 + float64(i)*plotStep
		cy := plotYBot - ratio*plotH
		pts[i] = pt{x: cx, y: cy}

		// Vertical cadence column bar.
		barH := ratio * plotH
		if c > 0 && barH < 2.0 {
			barH = 2.0
		}
		if barH > 0 {
			barFill := t.AccentGo
			barOpacity := "0.18"
			if i == 11 {
				barFill = t.AccentEmerald
				barOpacity = "0.28"
			}
			fmt.Fprintf(&b, `  <rect x="%s" y="%s" width="14" height="%s" rx="2" fill="%s" fill-opacity="%s"/>`+"\n",
				fmtCoord(cx-7), fmtCoord(plotYBot-barH), fmtCoord(barH), barFill, barOpacity)
		}
	}

	// Area polygon and trend polyline.
	var polyPts strings.Builder
	var areaPts strings.Builder
	fmt.Fprintf(&areaPts, "%s,%s ", fmtCoord(pts[0].x), fmtCoord(plotYBot))
	for i, p := range pts {
		if i > 0 {
			polyPts.WriteByte(' ')
		}
		pair := fmt.Sprintf("%s,%s", fmtCoord(p.x), fmtCoord(p.y))
		polyPts.WriteString(pair)
		areaPts.WriteString(pair)
		areaPts.WriteByte(' ')
	}
	fmt.Fprintf(&areaPts, "%s,%s", fmtCoord(pts[11].x), fmtCoord(plotYBot))

	fmt.Fprintf(&b, `  <polygon points="%s" fill="url(#cadenceAreaGrad)"/>`+"\n", areaPts.String())
	fmt.Fprintf(&b, `  <polyline points="%s" fill="none" stroke="%s" stroke-width="1.75" stroke-linejoin="round" stroke-linecap="round"/>`+"\n",
		polyPts.String(), t.AccentGo)

	// Vertex markers + animated live current-week indicator.
	for i := 0; i < 11; i++ {
		fmt.Fprintf(&b, `  <circle cx="%s" cy="%s" r="2.2" fill="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
			fmtCoord(pts[i].x), fmtCoord(pts[i].y), t.Surface, t.AccentGo)
	}
	fmt.Fprintf(&b, `  <circle cx="%s" cy="%s" r="6.5" fill="%s" class="pulse-halo"/>`+"\n",
		fmtCoord(pts[11].x), fmtCoord(pts[11].y), t.AccentEmerald)
	fmt.Fprintf(&b, `  <circle cx="%s" cy="%s" r="3" fill="%s"/>`+"\n",
		fmtCoord(pts[11].x), fmtCoord(pts[11].y), t.AccentEmerald)

	// X-axis tick labels.
	b.WriteString(`  <text x="472" y="153" text-anchor="start" class="axis-txt">12W AGO</text>` + "\n")
	b.WriteString(`  <text x="637" y="153" text-anchor="middle" class="axis-txt">6W AGO</text>` + "\n")
	b.WriteString(`  <text x="802" y="153" text-anchor="end" class="axis-txt">CURRENT</text>` + "\n")

	// ================= RIGHT PANEL: 2x2 LIVE KPI GRID =================
	kpis := []struct {
		x, y   int
		accent string
		label  string
		value  string
	}{
		{x: 441, y: 168, accent: t.AccentEmerald, label: "MERGED PRS", value: fmtInt(m.UpstreamMergedCount)},
		{x: 638, y: 168, accent: t.AccentRust, label: "GH RELEASES", value: fmtInt(m.TotalReleases)},
		{x: 441, y: 211, accent: t.AccentGo, label: "TOTAL STARS", value: fmtInt(m.TotalStars)},
		{x: 638, y: 211, accent: t.AccentIndigo, label: "ACTIVE (90D)", value: fmtInt(m.ActiveRepos90d)},
	}
	for _, k := range kpis {
		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="188" height="35" rx="5" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
			k.x, k.y, t.Surface, t.Border)
		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="3" height="21" rx="1.5" fill="%s"/>`+"\n",
			k.x+1, k.y+7, k.accent)
		fmt.Fprintf(&b, `  <text x="%d" y="%d" class="kpi-lbl">%s</text>`+"\n",
			k.x+12, k.y+21, escXML(k.label))
		fmt.Fprintf(&b, `  <text x="%d" y="%s" text-anchor="end" class="kpi-val" fill="%s">%s</text>`+"\n",
			k.x+176, fmtCoord(float64(k.y)+22.5), k.accent, escXML(k.value))
	}

	b.WriteString("</svg>\n")
	return []byte(b.String())
}

// computeStackedWidths computes contiguous proportional widths summing exactly to totalW,
// ensuring every non-zero segment gets at least minW pixels.
func computeStackedWidths(stats []model.LanguageStat, totalW, minW float64) []float64 {
	n := len(stats)
	out := make([]float64, n)
	if n == 0 || totalW <= 0 {
		return out
	}

	var totalPct float64
	for _, s := range stats {
		if s.Percent > 0 {
			totalPct += s.Percent
		}
	}
	if totalPct <= 0 {
		return out
	}

	var sum float64
	for i, s := range stats {
		if s.Percent <= 0 {
			continue
		}
		w := (s.Percent / totalPct) * totalW
		if w < minW {
			w = minW
		}
		out[i] = w
		sum += w
	}

	// Rescale proportionally if minW clamping pushed sum over totalW.
	if sum > 0 && math.Abs(sum-totalW) > 1e-6 {
		scale := totalW / sum
		for i := range out {
			out[i] *= scale
		}
	}
	return out
}

// niceScaleMax picks a crisp even ceiling for the cadence Y-axis so scaleMax/2 is an integer.
func niceScaleMax(peak int) int {
	if peak <= 0 {
		return 2
	}
	if peak <= 10 {
		if peak%2 == 1 {
			return peak + 1
		}
		return peak
	}
	exp := math.Pow(10, math.Floor(math.Log10(float64(peak))))
	norm := float64(peak) / exp
	var nice float64
	switch {
	case norm <= 1.2:
		nice = 1.2
	case norm <= 1.6:
		nice = 1.6
	case norm <= 2.0:
		nice = 2.0
	case norm <= 3.0:
		nice = 3.0
	case norm <= 4.0:
		nice = 4.0
	case norm <= 5.0:
		nice = 5.0
	case norm <= 6.0:
		nice = 6.0
	case norm <= 8.0:
		nice = 8.0
	default:
		nice = 10.0
	}
	val := int(math.Ceil(nice * exp))
	if val%2 == 1 {
		val++
	}
	if val < peak {
		val = peak + (peak % 2)
	}
	return val
}

func formatStackCounts(counts []model.StackCount, maxItems int) string {
	if len(counts) == 0 {
		return "No source repositories"
	}
	if maxItems <= 0 {
		maxItems = 5
	}
	limit := len(counts)
	if limit > maxItems {
		limit = maxItems
	}
	parts := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		parts = append(parts, fmt.Sprintf("%s %d", config.AbbrevLanguage(counts[i].Name), counts[i].Count))
	}
	return strings.Join(parts, " · ")
}
