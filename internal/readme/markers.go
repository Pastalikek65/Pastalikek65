package readme

import (
	"fmt"
	"strings"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

const (
	MarkerTelemetrySummary = "telemetry-summary"
	MarkerUpstreamPRs      = "upstream-prs"
	MarkerRepoIndex        = "repo-index"
	MarkerFooter           = "footer"
)

// ReplaceSection replaces the content bounded by exact <!-- START:name --> and
// <!-- END:name --> markers, preserving everything outside the markers untouched.
func ReplaceSection(doc, name, body string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("readme: marker name must not be empty")
	}

	normalizedDoc := normalizeLF(doc)
	startMarker := fmt.Sprintf("<!-- START:%s -->", name)
	endMarker := fmt.Sprintf("<!-- END:%s -->", name)

	startCount := strings.Count(normalizedDoc, startMarker)
	if startCount == 0 {
		return "", fmt.Errorf("readme: missing start marker %q", startMarker)
	}
	if startCount > 1 {
		return "", fmt.Errorf("readme: duplicate start marker %q (%d occurrences)", startMarker, startCount)
	}

	endCount := strings.Count(normalizedDoc, endMarker)
	if endCount == 0 {
		return "", fmt.Errorf("readme: missing end marker %q", endMarker)
	}
	if endCount > 1 {
		return "", fmt.Errorf("readme: duplicate end marker %q (%d occurrences)", endMarker, endCount)
	}

	startIdx := strings.Index(normalizedDoc, startMarker)
	endIdx := strings.Index(normalizedDoc, endMarker)
	if endIdx < startIdx+len(startMarker) {
		return "", fmt.Errorf("readme: end marker %q appears before start marker %q", endMarker, startMarker)
	}

	cleanBody := strings.TrimSpace(normalizeLF(body))
	var b strings.Builder
	b.Grow(len(normalizedDoc) + len(cleanBody) + 8)
	b.WriteString(normalizedDoc[:startIdx+len(startMarker)])
	b.WriteByte('\n')
	if cleanBody != "" {
		b.WriteString(cleanBody)
		b.WriteByte('\n')
	}
	b.WriteString(normalizedDoc[endIdx:])
	return b.String(), nil
}

// UpdateAll refreshes all 4 auto-managed README marker sections deterministically.
func UpdateAll(doc string, m model.DerivedMetrics, cfg config.Config) (string, error) {
	sections := []struct {
		name string
		body string
	}{
		{name: MarkerTelemetrySummary, body: RenderTelemetrySummary(m)},
		{name: MarkerUpstreamPRs, body: RenderUpstreamPRs(m, cfg)},
		{name: MarkerRepoIndex, body: RenderRepoIndex(m)},
		{name: MarkerFooter, body: RenderFooter(m)},
	}

	out := normalizeLF(doc)
	var err error
	for _, sec := range sections {
		out, err = ReplaceSection(out, sec.name, sec.body)
		if err != nil {
			return "", err
		}
	}
	return out, nil
}

func normalizeLF(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}
