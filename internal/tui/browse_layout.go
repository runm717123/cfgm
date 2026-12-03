package tui

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/files"
)

const (
	wideBrowseWidth = 90
	browsePaddingX  = 1
	fileRowHeight   = 3
)

func singleLine(text string) string {
	return strings.ReplaceAll(files.Safe(text), "\n", "\\n")
}

// Nested ANSI resets must restore the surrounding colors, not terminal defaults.
func renderWithBaseColors(style lipgloss.Style, text string) string {
	colors := ansi.NewStyle().ForegroundColor(style.GetForeground()).BackgroundColor(style.GetBackground()).String()
	// Chroma uses ESC[0m; Lip Gloss uses the equivalent ESC[m reset.
	text = strings.ReplaceAll(text, "\x1b[0m", ansi.ResetStyle)
	return style.Render(strings.ReplaceAll(text, ansi.ResetStyle, ansi.ResetStyle+colors))
}

// alignEnds clips the left label first, preserving the right-hand metadata.
func alignEnds(left, right string, width int) string {
	right = ansi.Truncate(right, max(0, width), "…")
	leftWidth := max(0, width-ansi.StringWidth(right)-1)
	left = ansi.Truncate(left, leftWidth, "…")
	return left + strings.Repeat(" ", max(0, width-ansi.StringWidth(left)-ansi.StringWidth(right))) + right
}

func (m *Model) browseWidths() [3]int {
	width := max(4, m.Width-2)
	if m.Width < wideBrowseWidth {
		return [3]int{width, width, width}
	}
	available := width - 2 // One column between panels.
	apps := available * 22 / 100
	paths := available * 33 / 100
	return [3]int{apps, paths, available - apps - paths}
}

type browseGeometry struct {
	panels      [3]image.Rectangle
	paddingY    int
	panelHeight int
	footerY     int
}

func (m *Model) browseGeometry(widths [3]int) browseGeometry {
	var layout browseGeometry
	if m.Height >= 12 {
		layout.paddingY = 1
	}
	wide := m.Width >= wideBrowseWidth
	layout.panelHeight = m.Height - 5 - 2*layout.paddingY
	if !wide {
		layout.panelHeight--
	}
	layout.panelHeight = max(3, layout.panelHeight)
	x, y := browsePaddingX, layout.paddingY+2
	for i, width := range widths {
		if wide || i == m.Focus {
			layout.panels[i] = image.Rect(x, y, x+width, y+layout.panelHeight)
			x += width + 1
		}
	}
	layout.footerY = y + layout.panelHeight + 2
	return layout
}

func browseRow(text string, width int, selected, focused bool) string {
	style := lipgloss.NewStyle().Foreground(browseText).Background(panelBackground)
	if selected {
		color := lipgloss.Color("#283448")
		if focused {
			color = lipgloss.Color("#364b78")
		}
		style = style.Background(color)
	}
	text = ansi.Truncate(text, width, "…")
	return renderWithBaseColors(style, text+strings.Repeat(" ", max(0, width-ansi.StringWidth(text))))
}

func browsePanel(title string, rows []string, width, height int, focused bool) string {
	color := browseBorder
	if focused {
		color = browseAccent
	}
	border := lipgloss.NewStyle().Foreground(color).Background(panelBackground)
	label := ansi.Truncate(" "+title+" ", width-2, "…")
	top := border.Render("╭") + lipgloss.NewStyle().Foreground(browseText).Background(browseBackground).Render(label) +
		border.Render(strings.Repeat("─", max(0, width-2-ansi.StringWidth(label)))+"╮")
	lines := []string{top}
	for i := 0; i < height-2; i++ {
		row := ""
		if i < len(rows) {
			row = rows[i]
		}
		bodyStyle := lipgloss.NewStyle().Foreground(browseText).Background(panelBackground)
		body := renderWithBaseColors(bodyStyle, " "+ansi.Truncate(row, width-4, "…")+strings.Repeat(" ", max(0, width-4-ansi.StringWidth(row)))+" ")
		lines = append(lines, border.Render("│")+body+border.Render("│"))
	}
	lines = append(lines, border.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return strings.Join(lines, "\n")
}

func (m *Model) browseApps(width, height int) []string {
	if len(m.Apps) == 0 {
		return []string{"No configuration files", "found yet.", "", "Ctrl+O config"}
	}
	start, end := visibleRows(len(m.Apps), m.AppIndex, height)
	var rows []string
	for i := start; i < end; i++ {
		app := m.Apps[i]
		prefix := "  "
		if i == m.AppIndex {
			prefix = "› "
		}
		text := alignEnds(prefix+singleLine(app.Name), fmt.Sprint(len(app.Files)), width)
		rows = append(rows, browseRow(text, width, i == m.AppIndex, m.Focus == 0))
	}
	return rows
}

func (m *Model) browseFileStart(height int) int {
	// Keep each filename with its path, including when only one row fits.
	perScreen := max(1, height/fileRowHeight)
	return max(0, m.FileIndex-perScreen+1) * fileRowHeight
}

func (m *Model) browseFiles(width, height int) []string {
	if len(m.Apps) == 0 {
		return nil
	}
	var rows []string
	for i, file := range m.Apps[m.AppIndex].Files {
		prefix := "  "
		if i == m.FileIndex {
			prefix = "› "
		}
		label := lipgloss.NewStyle().Foreground(lipgloss.Color("#9eceb2")).Render(file.SourceLabel())
		text := alignEnds(prefix+singleLine(filepath.Base(file.Path)), label, width)
		rows = append(rows, browseRow(text, width, i == m.FileIndex, m.Focus == 1))
		path := ansi.Truncate(singleLine(searchPath(file.Path, m.Home)), max(1, width-1), "…")
		rows = append(rows, lipgloss.NewStyle().Foreground(browseMuted).Render(" "+path), "")
	}
	start := m.browseFileStart(height)
	return rows[start:min(len(rows), start+height)]
}

type browsePreviewRow struct {
	text string
	line int
}

func (m *Model) browsePreviewRows(width int) ([]browsePreviewRow, int) {
	if m.Preview.Status != files.Available && m.Preview.Status != "" {
		return []browsePreviewRow{{text: string(m.Preview.Status)}}, 0
	}
	if m.Preview.Plain == "" {
		text := "Select a file to preview"
		if m.Selected().Path != "" {
			text = "Loading preview…"
			if m.Preview.Status == files.Available {
				text = "Empty file"
			}
		}
		return []browsePreviewRow{{text: text}}, 0
	}
	content := m.Preview.Styled
	if content == "" {
		content = m.Preview.Plain
	}
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	digits := len(fmt.Sprint(len(lines)))
	var rows []browsePreviewRow
	for i, line := range lines {
		wrapped := strings.Split(ansi.Hardwrap(line, max(1, width-digits-2), true), "\n")
		for j, part := range wrapped {
			gutter := strings.Repeat(" ", digits+2)
			if j == 0 {
				gutter = fmt.Sprintf("%*d  ", digits, i+1)
			}
			rows = append(rows, browsePreviewRow{lipgloss.NewStyle().Foreground(browseMuted).Render(gutter) + part, i + 1})
		}
	}
	return rows, len(lines)
}

func (m *Model) scrollBrowsePreview(delta int) {
	if delta < 0 {
		m.Scroll = max(0, m.Scroll+delta)
		return
	}
	rows, _ := m.browsePreviewRows(m.browseWidths()[2] - 4)
	m.Scroll = min(m.Scroll+delta, max(0, len(rows)-1))
}

func previewFormat(path, appID string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return "JSON"
	case ".toml":
		return "TOML"
	case ".fish":
		return "Fish"
	case ".lua":
		return "Lua"
	}
	if appID == "git" {
		return "Git config"
	}
	return "Text"
}

func (m *Model) browsePreview(width, height int) ([]string, string) {
	file := m.Selected()
	if file.Path == "" {
		return []string{"Select a file to preview"}, ""
	}
	muted := lipgloss.NewStyle().Foreground(browseMuted)
	rows := []string{alignEnds(singleLine(filepath.Base(file.Path)), muted.Render(previewFormat(file.Path, file.AppID)), width),
		muted.Render(strings.Repeat("─", width))}
	if file.Reason != "" {
		rows = append(rows, muted.Render(ansi.Truncate(singleLine(file.SourceLabel()+": "+file.Reason), width, "…")))
	}
	content, total := m.browsePreviewRows(width)
	start := min(m.Scroll, max(0, len(content)-1))
	end := min(len(content), start+max(0, height-len(rows)))
	for _, row := range content[start:end] {
		rows = append(rows, row.text)
	}
	position := ""
	if total > 0 && end > start {
		position = fmt.Sprintf("%d–%d of %d lines", content[start].line, content[end-1].line, total)
		if m.Preview.More || m.PageIndex > 0 {
			position += fmt.Sprintf(" · page %d", m.PageIndex+1)
			if m.Preview.More {
				position += " · more"
			}
		}
	}
	return rows, position
}

func (m *Model) browseHeader(width int) string {
	title := lipgloss.NewStyle().Foreground(browseAccent).Bold(true).Render("Config Manager (cfgm)")
	if m.Version != "" {
		title += lipgloss.NewStyle().Foreground(browseMuted).Render("  " + singleLine(m.Version))
	}
	path := singleLine(searchPath(m.Selected().Path, m.Home))
	pathWidth := max(0, width-ansi.StringWidth(title)-2)
	if pathWidth == 0 {
		path = ""
	} else if ansi.StringWidth(path) > pathWidth {
		path = ansi.TruncateLeft(path, ansi.StringWidth(path)-max(0, pathWidth-1), "…")
	}
	return alignEnds(title, lipgloss.NewStyle().Foreground(browseMuted).Render(path), width)
}

type browseControl struct {
	label string
	key   tea.KeyPressMsg
}

type browseControlRow struct {
	controls  []browseControl
	separator string
}

func (r browseControlRow) render(active int) string {
	labels := make([]string, len(r.controls))
	for i, control := range r.controls {
		labels[i] = control.label
		if i == active {
			labels[i] = accent(control.label)
		}
	}
	return strings.Join(labels, r.separator)
}

func (r browseControlRow) keyAt(x int) (tea.KeyPressMsg, bool) {
	for _, control := range r.controls {
		width := ansi.StringWidth(control.label)
		if x >= 0 && x < width {
			return control.key, true
		}
		x -= width + ansi.StringWidth(r.separator)
	}
	return tea.KeyPressMsg{}, false
}

var browseTabs = browseControlRow{controls: []browseControl{
	{"1 Apps", tea.KeyPressMsg{Code: '1'}},
	{"2 Files", tea.KeyPressMsg{Code: '2'}},
	{"3 Preview", tea.KeyPressMsg{Code: '3'}},
}, separator: "  "}

func (m *Model) browseFooterRows(width int) []browseControlRow {
	search := browseControl{"/ Search", tea.KeyPressMsg{Code: '/'}}
	edit := browseControl{"e Edit", tea.KeyPressMsg{Code: 'e'}}
	rescan := browseControl{"r Rescan", tea.KeyPressMsg{Code: 'r'}}
	config := browseControl{"Ctrl+O config", tea.KeyPressMsg{Code: 'o', Mod: tea.ModCtrl}}
	shortcuts := browseControl{"Ctrl+K Shortcuts", tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}}
	quit := browseControl{"q Quit", tea.KeyPressMsg{Code: 'q'}}
	if m.Width < wideBrowseWidth {
		search.label, edit.label, quit.label = "/ search", "e edit", "q quit"
		shortcuts.label = "Ctrl+K shortcuts"
		if width < 36 {
			shortcuts.label = "Ctrl+K"
		}
		return []browseControlRow{
			{[]browseControl{search, edit, quit}, " · "},
			{[]browseControl{config, shortcuts}, " · "},
		}
	}
	controls := []browseControl{search, edit, rescan, config, shortcuts, quit}
	labelWidth := 0
	for _, control := range controls {
		labelWidth += ansi.StringWidth(control.label)
	}
	gap := max(1, (width-labelWidth)/(len(controls)-1))
	return []browseControlRow{{controls, strings.Repeat(" ", gap)}}
}

func (m *Model) browseFooter(width int) string {
	var lines []string
	for _, row := range m.browseFooterRows(width) {
		lines = append(lines, row.render(-1))
	}
	return lipgloss.NewStyle().Width(width).Foreground(browseText).Background(lipgloss.Color("#202430")).Render(strings.Join(lines, "\n"))
}

func (m *Model) browseLayout() string {
	width := m.Width - 2*browsePaddingX
	widths := m.browseWidths()
	layout := m.browseGeometry(widths)
	height := layout.panelHeight
	preview, position := m.browsePreview(widths[2]-4, height-2)
	panels := []struct {
		title string
		rows  []string
	}{
		{"1 Applications", m.browseApps(widths[0]-4, height-2)},
		{"2 Files", m.browseFiles(widths[1]-4, height-2)},
		{"3 Preview", preview},
	}
	var rendered []string
	for i, panel := range panels {
		if !layout.panels[i].Empty() {
			rendered = append(rendered, browsePanel(panel.title, panel.rows, widths[i], height, i == m.Focus))
		}
	}
	status := singleLine(m.scanStatus())
	color := browseMuted
	if m.ScanProgress.Incomplete || len(m.Diagnostics) > 0 {
		color = lipgloss.Color("#e0af68")
		if status == "" {
			status = "Diagnostics available"
		}
		status = "▲ " + status
	}
	if len(m.Diagnostics) > 0 {
		status += fmt.Sprintf(" · %s (%d diagnostics; ? view all)", singleLine(m.Diagnostics[0]), len(m.Diagnostics))
	}
	status = lipgloss.NewStyle().Foreground(color).Render(status)
	if m.Width < wideBrowseWidth && m.Focus != 2 {
		position = ""
	}
	status = alignEnds(status, lipgloss.NewStyle().Foreground(browseMuted).Render(position), width)
	rule := lipgloss.NewStyle().Foreground(browseBorder).Render(strings.Repeat("─", width))
	if m.Width < wideBrowseWidth {
		rule = browseTabs.render(m.Focus)
	}
	body := m.browseHeader(width) + "\n" + rule + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, renderedWithGaps(rendered)...) +
		"\n" + status + "\n\n" + m.browseFooter(width)
	style := lipgloss.NewStyle().Width(m.Width).MaxWidth(m.Width).Padding(layout.paddingY, browsePaddingX).
		Foreground(browseText).Background(browseBackground)
	return renderWithBaseColors(style, body)
}

func renderedWithGaps(panels []string) []string {
	var result []string
	for i, panel := range panels {
		if i > 0 {
			result = append(result, " ")
		}
		result = append(result, panel)
	}
	return result
}
