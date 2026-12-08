package readme

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/Pastalikek65/Pastalikek65/internal/config"
	"github.com/Pastalikek65/Pastalikek65/internal/model"
)

// RenderTelemetrySummary renders the accessible single-line text summary under the telemetry SVG.
func RenderTelemetrySummary(m model.DerivedMetrics) string {
	stackParts := make([]string, 0, 4)
	for i, st := range m.StackRepoCounts {
		if i >= 4 {
			break
		}
		stackParts = append(stackParts, fmt.Sprintf("%s (%d)", st.Name, st.Count))
	}
	stackText := "N/A"
	if len(stackParts) > 0 {
		stackText = strings.Join(stackParts, ", ")
	}

	return fmt.Sprintf(
		`<p align="center">
  <sub><strong>%d</strong> active source repos · <strong>%d</strong> contributions (1y) · <strong>%d</strong> merged upstream PRs · <strong>%d</strong> GitHub releases · Primary stacks: %s · Data rev <code>%s</code></sub>
</p>`,
		m.SourceRepoCount,
		m.TotalContributions,
		m.UpstreamMergedCount,
		m.TotalReleases,
		escapeHTMLText(stackText),
		escapeHTMLText(m.DataRevisionDate),
	)
}

// RenderUpstreamPRs renders the merged upstream open-source pull requests table.
func RenderUpstreamPRs(m model.DerivedMetrics, cfg config.Config) string {
	login := m.Login
	if login == "" {
		login = "Pastalikek65"
	}
	searchQ := fmt.Sprintf("author:%s type:pr is:merged -user:%s", login, login)
	searchURL := "https://github.com/search?q=" + url.QueryEscape(searchQ) + "&type=pullrequests"

	if len(m.SortedUpstreamPRs) == 0 {
		return fmt.Sprintf(
			`_No merged upstream pull requests recorded yet._ · [Search pull requests](%s)`,
			searchURL,
		)
	}

	limit := cfg.MaxUpstreamPRs
	if limit <= 0 {
		limit = 15
	}
	items := m.SortedUpstreamPRs
	if len(items) > limit {
		items = items[:limit]
	}

	var b strings.Builder
	b.WriteString("| Repository | Pull Request | Merged |\n")
	b.WriteString("| :--- | :--- | :---: |\n")
	for _, pr := range items {
		repoLink := fmt.Sprintf("[**%s**](%s)", escapeTableCell(pr.RepoWithOwner), safeMarkdownURL(pr.RepoURL))
		title := escapeTableCell(truncateMarkdown(pr.Title, 96))
		prLink := fmt.Sprintf("[#%d](%s) — %s", pr.Number, safeMarkdownURL(pr.URL), title)
		mergedDate := "—"
		if !pr.MergedAt.IsZero() {
			mergedDate = "`" + pr.MergedAt.UTC().Format("2006-01-02") + "`"
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", repoLink, prLink, mergedDate)
	}

	fmt.Fprintf(&b,
		"\n<sub><strong>%d</strong> merged upstream pull requests across <strong>%d</strong> external repositories · <a href=\"%s\">Browse all merged upstream PRs</a></sub>",
		m.UpstreamMergedCount,
		m.UpstreamRepoCount,
		searchURL,
	)
	return b.String()
}

// RenderRepoIndex renders the complete public non-fork source repository table.
func RenderRepoIndex(m model.DerivedMetrics) string {
	if len(m.SortedSourceRepos) == 0 {
		return "_No public non-fork source repositories found._"
	}

	var b strings.Builder
	b.WriteString("| Repository | Stack | Description | Release / Stars | Updated |\n")
	b.WriteString("| :--- | :---: | :--- | :---: | :---: |\n")

	for _, r := range m.SortedSourceRepos {
		repoLink := fmt.Sprintf("[**%s**](%s)", escapeTableCell(r.Name), safeMarkdownURL(r.URL))

		stack := "—"
		if strings.TrimSpace(r.PrimaryLanguage) != "" {
			stack = "`" + escapeTableCell(r.PrimaryLanguage) + "`"
		}

		desc := "—"
		if strings.TrimSpace(r.Description) != "" {
			desc = escapeTableCell(truncateMarkdown(r.Description, 128))
		}

		relParts := make([]string, 0, 2)
		if strings.TrimSpace(r.LatestRelease) != "" {
			relParts = append(relParts, "`"+escapeTableCell(r.LatestRelease)+"`")
		}
		if r.Stars > 0 {
			relParts = append(relParts, fmt.Sprintf("★ %d", r.Stars))
		}
		relCell := "—"
		if len(relParts) > 0 {
			relCell = strings.Join(relParts, " · ")
		}

		updated := "—"
		if !r.PushedAt.IsZero() {
			updated = "`" + r.PushedAt.UTC().Format("2006-01-02") + "`"
		}

		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", repoLink, stack, desc, relCell, updated)
	}

	return strings.TrimRight(b.String(), "\n")
}

// RenderFooter renders the deterministic autonomous provenance footer.
func RenderFooter(m model.DerivedMetrics) string {
	return fmt.Sprintf(
		`<p align="center">
  <sub>Autonomously rendered by <a href="cmd/profilegen"><code>cmd/profilegen</code></a> (zero-dependency Go) via <a href=".github/workflows/update-profile.yml">GitHub Actions</a> · Data revision: <code>%s</code> · SVGs validated with <code>encoding/xml</code></sub>
</p>`,
		escapeHTMLText(m.DataRevisionDate),
	)
}

func escapeTableCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return s
}

func safeMarkdownURL(u string) string {
	u = strings.TrimSpace(u)
	u = strings.ReplaceAll(u, " ", "%20")
	u = strings.ReplaceAll(u, "(", "%28")
	u = strings.ReplaceAll(u, ")", "%29")
	return u
}

func escapeHTMLText(s string) string {
	repl := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
	)
	return repl.Replace(s)
}

func truncateMarkdown(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return strings.TrimRight(string(runes[:maxRunes-1]), " ") + "…"
}
