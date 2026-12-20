package tui

import (
	"fmt"
	"image"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/files"
)

func (m *Model) searchInnerWidth() int {
	if m.Height >= 14 {
		return max(1, m.Width-4)
	}
	return max(1, m.Width)
}

func searchLine(text string, width int, selected bool) string {
	text = strings.ReplaceAll(files.Safe(text), "\n", "\\n")
	style := lipgloss.NewStyle().Width(width).MaxWidth(width).Foreground(browseText).Background(panelBackground)
	if selected {
		style = style.Background(selectionBackground)
	}
	return renderWithBaseColors(style, ansi.Truncate(text, max(1, width), "…"))
}

type searchResultRow struct {
	text  string
	index int
}

func (m *Model) visibleSearchRows(height int) []searchResultRow {
	if height < 1 {
		return nil
	}
	var rows []searchResultRow
	selectedRow := 0
	lastPath := ""
	for i, result := range m.SearchResults {
		path := searchPath(result.File.Path, m.Home)
		if m.SearchMode == ContentSearch && result.File.Path != lastPath {
			if len(rows) > 0 {
				rows = append(rows, searchResultRow{index: -1})
			}
			rows = append(rows, searchResultRow{text: path, index: -1})
			lastPath = result.File.Path
		}
		text := "  " + path
		if m.SearchMode == ContentSearch {
			text = fmt.Sprintf("  %d: %s", result.Line, result.Text)
		}
		if i == m.ResultIndex {
			selectedRow = len(rows)
			text = "> " + strings.TrimPrefix(text, "  ")
		}
		rows = append(rows, searchResultRow{text: text, index: i})
	}
	if len(rows) == 0 {
		text := "No matches"
		if m.SearchBusy {
			text = "Searching…"
		}
		if m.SearchMode == ContentSearch && m.Search.Value() == "" {
			text = "Enter a regex to search contents"
		}
		rows = []searchResultRow{{text: text, index: -1}}
	}
	start, end := visibleRows(len(rows), selectedRow, height)
	return rows[start:end]
}

func (m *Model) searchResultLines(width, height int) []string {
	var lines []string
	for _, row := range m.visibleSearchRows(height) {
		lines = append(lines, searchLine(row.text, width, row.index == m.ResultIndex))
	}
	return lines
}

func (m *Model) searchPreviewLines(width, height int) []string {
	if height < 1 {
		return nil
	}
	if m.searchSelection().File.Path == "" {
		return []string{searchLine("Select a result to preview", width, false)}
	}
	if m.Preview.Status != "" && m.Preview.Status != files.Available {
		return []string{searchLine(string(m.Preview.Status), width, false)}
	}
	lines := strings.Split(m.Preview.Plain, "\n")
	selected := m.searchSelection().Line - m.Preview.FirstLine
	start := 0
	if m.SearchMode == ContentSearch && m.Preview.FirstLine > 0 {
		start = max(0, min(selected-height/2, len(lines)-height))
	}
	end := min(len(lines), start+height)
	digits := len(fmt.Sprint(m.Preview.FirstLine + end))
	var rows []string
	for i := start; i < end; i++ {
		text := lines[i]
		highlight := false
		if m.SearchMode == ContentSearch && m.Preview.FirstLine > 0 {
			number := m.Preview.FirstLine + i
			text = fmt.Sprintf("%*d  %s", digits, number, text)
			highlight = number == m.searchSelection().Line
		}
		rows = append(rows, searchLine(text, width, highlight))
	}
	return rows
}

func searchPanel(title string, rows []string, width, height int, active bool) string {
	color := browseBorder
	if active {
		color = browseAccent
	}
	body := title
	if len(rows) > 0 {
		body += "\n" + strings.Join(rows, "\n")
	}
	return lipgloss.NewStyle().Width(width + 2).Height(height).MaxHeight(height).MaxWidth(width + 2).
		Border(lipgloss.NormalBorder()).BorderForeground(color).BorderBackground(panelBackground).
		Foreground(browseText).Background(panelBackground).Render(body)
}

type searchGeometry struct {
	framed, stacked  bool
	queryWidth       int
	tabs             [2]image.Rectangle
	results, preview image.Rectangle
}

func (m *Model) searchGeometry(inner int) searchGeometry {
	layout := searchGeometry{framed: m.Height >= 14}
	x, inputY, panelsY := 0, 2, 5
	paneHeight := max(3, m.Height-6)
	if layout.framed {
		x, inputY, panelsY = 2, 4, 7
		paneHeight = max(3, m.Height-10)
	}
	// The input border and gap after the query both occupy one column.
	tabWidth := min(10, max(8, (inner-8)/2))
	layout.queryWidth = max(1, inner-2*tabWidth-4)
	tabX := x + layout.queryWidth + 2
	for i := range layout.tabs {
		layout.tabs[i] = image.Rect(tabX, inputY, tabX+tabWidth, inputY+1)
		tabX += tabWidth + 1
	}
	layout.stacked = m.Width < 70 && paneHeight >= 9
	if layout.stacked {
		firstHeight := (paneHeight - 1) / 2
		layout.results = image.Rect(x, panelsY, x+inner, panelsY+firstHeight)
		layout.preview = image.Rect(x, layout.results.Max.Y, x+inner, panelsY+paneHeight-1)
	} else {
		leftWidth := max(1, (inner-1)/2-2) + 2
		layout.results = image.Rect(x, panelsY, x+leftWidth, panelsY+paneHeight)
		layout.preview = image.Rect(layout.results.Max.X+1, panelsY, x+inner, panelsY+paneHeight)
	}
	return layout
}

func (m *Model) searchView() string {
	inner := m.searchInnerWidth()
	layout := m.searchGeometry(inner)
	rootStyle := lipgloss.NewStyle().Width(inner).Foreground(browseText).Background(browseBackground)
	tabWidth := layout.tabs[0].Dx()
	tab := func(label string, active bool) string {
		style := lipgloss.NewStyle().Width(tabWidth).Align(lipgloss.Center).Foreground(browseMuted).Background(panelBackground)
		if active {
			style = style.Foreground(browseText).Background(selectionBackground)
		}
		return style.Render(label)
	}
	tabs := tab("Pathname", m.SearchMode == PathnameSearch) + " " + tab("Content", m.SearchMode == ContentSearch)
	queryWidth := layout.queryWidth
	query := lipgloss.NewStyle().Width(queryWidth).Background(panelBackground).Render(ansi.Truncate(m.Search.View(), queryWidth, ""))
	input := lipgloss.NewStyle().Width(inner).Background(panelBackground).Border(lipgloss.NormalBorder()).BorderForeground(browseAccent).BorderBackground(panelBackground).Render(query + " " + tabs)
	paths := map[string]bool{}
	for _, result := range m.SearchResults {
		paths[result.File.Path] = true
	}
	status := fmt.Sprintf("%d files found · Regex", len(m.SearchResults))
	if m.SearchMode == ContentSearch {
		status = fmt.Sprintf("%d matching lines · %d files · Regex", len(m.SearchResults), len(paths))
	}
	if m.SearchBusy {
		status = "Searching… · Regex"
	}
	if m.SearchError != "" {
		status += " · " + m.SearchError
	}
	statusColor := browseMuted
	if m.SearchError != "" {
		statusColor = errorColor
	}
	status = rootStyle.Foreground(statusColor).Render(clipLines(strings.ReplaceAll(files.Safe(status), "\n", " "), inner))
	leftWidth, leftHeight := layout.results.Dx()-2, layout.results.Dy()
	rightWidth, rightHeight := layout.preview.Dx()-2, layout.preview.Dy()
	results := searchPanel("Results", m.searchResultLines(leftWidth, leftHeight-3), leftWidth, leftHeight, true)
	preview := searchPanel("Preview", m.searchPreviewLines(rightWidth, rightHeight-3), rightWidth, rightHeight, false)
	var panels string
	if layout.stacked {
		panels = lipgloss.JoinVertical(lipgloss.Left, results, preview)
	} else {
		panels = lipgloss.JoinHorizontal(lipgloss.Top, results, " ", preview)
	}
	footer := rootStyle.Foreground(browseMuted).Render(clipLines("Tab mode · ↑/↓ move · Enter open · Ctrl+E edit · Esc back", inner))
	titleText := "Config Manager / Global Search"
	if m.Mode == AIAgentConfiguration {
		titleText = "AI Agent Configuration / Search"
	}
	title := rootStyle.Render(clipLines(titleText, inner))
	if layout.framed {
		blank := rootStyle.Render("")
		body := title + "\n" + blank + "\n" + input + "\n" + status + "\n" + panels + "\n" + blank + "\n" + footer
		style := lipgloss.NewStyle().Width(m.Width).MaxWidth(m.Width).Padding(0, 1).
			Border(lipgloss.RoundedBorder()).BorderForeground(browseBorder).BorderBackground(browseBackground).
			Foreground(browseText).Background(browseBackground)
		return renderWithBaseColors(style, body)
	}
	style := lipgloss.NewStyle().Width(m.Width).Height(m.Height).Foreground(browseText).Background(browseBackground)
	return renderWithBaseColors(style, clipLines(title+"\n"+input+"\n"+status+"\n"+panels+"\n"+footer, m.Width))
}
