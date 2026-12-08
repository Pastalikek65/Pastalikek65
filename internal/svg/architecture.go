package svg

import (
	"fmt"
	"strings"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

// RenderArchitecture generates the 850x240 4-vertical systems architecture diagram SVG.
func RenderArchitecture(m model.DerivedMetrics, cfg config.Config, t Theme) []byte {
	var b strings.Builder
	b.Grow(8192)

	displayName := truncateRunes(m.DisplayName, 24)
	titleText := fmt.Sprintf("%s — Systems Architecture", displayName)
	descText := fmt.Sprintf(
		"Four-vertical engineering architecture for %s spanning AI Agent Infra, Rust + PyO3 accelerators, zero-dependency Go primitives, and GeoAI & Edge systems connected over a shared invariants bus.",
		displayName,
	)

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-labelledby="title desc">`+"\n",
		CanvasWidth, ArchHeight, CanvasWidth, ArchHeight)
	fmt.Fprintf(&b, `  <title id="title">%s</title>`+"\n", escXML(titleText))
	fmt.Fprintf(&b, `  <desc id="desc">%s</desc>`+"\n", escXML(descText))

	b.WriteString("  <defs>\n")
	writeCommonDefs(&b, t, CanvasWidth, ArchHeight)
	b.WriteString("  </defs>\n")

	fmt.Fprintf(&b, `  <style>
    .sys-hdr { font-family: %s; font-size: 10px; font-weight: 700; letter-spacing: 1.3px; fill: %s; }
    .sys-meta { font-family: %s; font-size: 8.5px; font-weight: 500; letter-spacing: 0.7px; fill: %s; }
    .col-hdr { font-family: %s; font-size: 9px; font-weight: 700; letter-spacing: 0.8px; fill: %s; }
    .node-name { font-family: %s; font-size: 10px; font-weight: 700; fill: %s; }
    .node-name-lg { font-family: %s; font-size: 10.5px; font-weight: 700; fill: %s; }
    .node-badge { font-family: %s; font-size: 8.5px; font-weight: 700; letter-spacing: 0.2px; }
    .node-sub { font-family: %s; font-size: 8.5px; font-weight: 500; fill: %s; }
    .node-sub-lg { font-family: %s; font-size: 9px; font-weight: 500; fill: %s; }
    .node-detail { font-family: %s; font-size: 8px; font-weight: 500; fill: %s; }
    .pillar-txt { font-family: %s; font-size: 8.5px; font-weight: 700; letter-spacing: 0.6px; fill: %s; }
    @keyframes busFlow {
      from { stroke-dashoffset: 38; }
      to { stroke-dashoffset: 0; }
    }
    .bus-flow { animation: busFlow 3.6s linear infinite; }
    @media (prefers-reduced-motion: reduce) {
      .bus-flow { animation: none; }
    }
  </style>`+"\n",
		fontMono, t.TextPrimary,
		fontMono, t.TextMuted,
		fontMono, t.TextPrimary,
		fontMono, t.TextPrimary,
		fontMono, t.TextPrimary,
		fontMono,
		fontSans, t.TextSecondary,
		fontSans, t.TextSecondary,
		fontMono, t.TextMuted,
		fontMono, t.TextPrimary,
	)

	writeBlueprintSubstrate(&b, t, CanvasWidth, ArchHeight)

	// Top header strip.
	fmt.Fprintf(&b, `  <rect x="24" y="12" width="8" height="8" rx="1.5" fill="%s"/>`+"\n", t.AccentRust)
	b.WriteString(`  <text x="38" y="19.5" class="sys-hdr">SYS // ECOSYSTEM.ARCHITECTURE</text>` + "\n")
	b.WriteString(`  <text x="826" y="19.5" text-anchor="end" class="sys-meta">4 VERTICALS · ZERO-CLOUD · SYSTEMS PRIMITIVES</text>` + "\n")
	fmt.Fprintf(&b, `  <line x1="24" y1="32" x2="826" y2="32" stroke="%s" stroke-width="1"/>`+"\n", t.Divider)

	cols := cfg.ArchitectureCols
	if len(cols) > 4 {
		cols = cols[:4]
	}

	const (
		colStartX = 24
		colW      = 190
		colGap    = 14
		hdrY      = 42
		hdrH      = 20
		nodesTopY = 68
		nodesH    = 104
		busTopY   = 172
		busMidY   = 183
		busBotY   = 194
	)

	centers := make([]int, 0, len(cols))
	colAccents := make([]string, 0, len(cols))

	for ci, col := range cols {
		colX := colStartX + ci*(colW+colGap)
		accent := t.AccentByKey(col.Accent)
		centers = append(centers, colX+colW/2)
		colAccents = append(colAccents, accent)

		// Column header band.
		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="%d" height="%d" rx="4" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
			colX, hdrY, colW, hdrH, t.SurfaceAlt, t.Border)
		fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="3" height="%d" rx="1.5" fill="%s"/>`+"\n",
			colX+1, hdrY+3, hdrH-6, accent)
		colLabel := fmt.Sprintf("%s // %s", col.Index, col.Title)
		fmt.Fprintf(&b, `  <text x="%d" y="%d" class="col-hdr">%s</text>`+"\n",
			colX+10, hdrY+13, escXML(truncateRunes(colLabel, 24)))

		nodes := col.Nodes
		if len(nodes) > 3 {
			nodes = nodes[:3]
		}
		if len(nodes) == 0 {
			continue
		}

		// Compute card geometry cleanly for 1, 2, or 3 nodes inside the 104px vertical slot.
		var gap int
		if len(nodes) == 2 {
			gap = 6
		} else if len(nodes) == 3 {
			gap = 4
		}
		nodeH := (nodesH - gap*(len(nodes)-1)) / len(nodes)

		for ni, node := range nodes {
			ny := nodesTopY + ni*(nodeH+gap)
			badge := hydrateNodeBadge(node, m.RepoByLowerName)

			fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="%d" height="%d" rx="5" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
				colX, ny, colW, nodeH, t.Surface, t.Border)
			fmt.Fprintf(&b, `  <rect x="%d" y="%d" width="2.5" height="%d" rx="1.25" fill="%s"/>`+"\n",
				colX+1, ny+6, nodeH-12, accent)

			if nodeH >= 46 {
				// 2-node spacious layout: title + badge + subtitle + secondary micro-detail.
				fmt.Fprintf(&b, `  <text x="%d" y="%d" class="node-name-lg">%s</text>`+"\n",
					colX+10, ny+16, escXML(truncateRunes(node.RepoName, 16)))
				fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="end" class="node-badge" fill="%s">%s</text>`+"\n",
					colX+colW-9, ny+16, accent, escXML(truncateRunes(badge, 10)))
				fmt.Fprintf(&b, `  <text x="%d" y="%d" class="node-sub-lg">%s</text>`+"\n",
					colX+10, ny+30, escXML(truncateRunes(node.Subtitle, 30)))
				if strings.TrimSpace(node.Detail) != "" {
					fmt.Fprintf(&b, `  <text x="%d" y="%d" class="node-detail">%s</text>`+"\n",
						colX+10, ny+42, escXML(truncateRunes(node.Detail, 30)))
				}
			} else {
				// 3-node crisp layout: title + badge + subtitle.
				fmt.Fprintf(&b, `  <text x="%d" y="%s" class="node-name">%s</text>`+"\n",
					colX+10, fmtCoord(float64(ny)+13.5), escXML(truncateRunes(node.RepoName, 16)))
				fmt.Fprintf(&b, `  <text x="%d" y="%s" text-anchor="end" class="node-badge" fill="%s">%s</text>`+"\n",
					colX+colW-9, fmtCoord(float64(ny)+13.5), accent, escXML(truncateRunes(badge, 10)))
				fmt.Fprintf(&b, `  <text x="%d" y="%s" class="node-sub">%s</text>`+"\n",
					colX+10, fmtCoord(float64(ny)+25.5), escXML(truncateRunes(node.Subtitle, 29)))
			}
		}
	}

	// Orthogonal bus connectors + animated signal trace (drawn behind port rings).
	if len(centers) >= 2 {
		firstX := centers[0]
		lastX := centers[len(centers)-1]
		fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1"/>`+"\n",
			firstX, busMidY, lastX, busMidY, t.Border)
		fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1.25" stroke-opacity="0.65" stroke-dasharray="5 14" class="bus-flow"/>`+"\n",
			firstX, busMidY, lastX, busMidY, t.AccentGo)
	}
	for _, cx := range centers {
		fmt.Fprintf(&b, `  <line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1"/>`+"\n",
			cx, busTopY, cx, busBotY, t.Border)
	}

	// Shared foundation invariants bar (4 equal segments across 802px).
	fmt.Fprintf(&b, `  <rect x="24" y="194" width="802" height="32" rx="6" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
		t.Surface, t.Border)
	const segW = 802.0 / 4.0
	for i := 1; i < 4; i++ {
		dx := 24.0 + float64(i)*segW
		fmt.Fprintf(&b, `  <line x1="%s" y1="200" x2="%s" y2="220" stroke="%s" stroke-width="1"/>`+"\n",
			fmtCoord(dx), fmtCoord(dx), t.Divider)
	}
	for i, pillar := range cfg.FoundationPillars {
		cx := 24.0 + (float64(i)+0.5)*segW
		fmt.Fprintf(&b, `  <text x="%s" y="213.5" text-anchor="middle" class="pillar-txt">%s</text>`+"\n",
			fmtCoord(cx), escXML(truncateRunes(pillar, 28)))
	}

	// Bus port junction rings painted last so both top (172) and bottom (194) circles render full and crisp.
	for i, cx := range centers {
		fmt.Fprintf(&b, `  <circle cx="%d" cy="%d" r="2.5" fill="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
			cx, busTopY, t.Surface, colAccents[i])
		fmt.Fprintf(&b, `  <circle cx="%d" cy="%d" r="2.5" fill="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
			cx, busBotY, t.Surface, colAccents[i])
	}

	b.WriteString("</svg>\n")
	return []byte(b.String())
}

func hydrateNodeBadge(node config.ArchNode, repos map[string]model.Repository) string {
	if repos != nil {
		if r, ok := repos[strings.ToLower(node.RepoName)]; ok {
			if tag := strings.TrimSpace(r.LatestRelease); tag != "" {
				return tag
			}
			if pl := config.AbbrevLanguage(r.PrimaryLanguage); pl != "" {
				return pl
			}
		}
	}
	if strings.TrimSpace(node.FallbackBadge) != "" {
		return node.FallbackBadge
	}
	return "SRC"
}
