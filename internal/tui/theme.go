package tui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/files"
)

// All screens share the browse palette, including inputs and transient dialogs.
var (
	browseBackground    = lipgloss.Color("#0f1117")
	panelBackground     = lipgloss.Color("#181b24")
	browseText          = lipgloss.Color("#c0caf5")
	browseMuted         = lipgloss.Color("#737c99")
	browseAccent        = lipgloss.Color("#7aa2f7")
	browseBorder        = lipgloss.Color("#414868")
	selectionBackground = lipgloss.Color("#33467c")
	keyBackground       = lipgloss.Color("#292f40")
	errorColor          = lipgloss.Color("#f7768e")
	warningColor        = lipgloss.Color("#e0af68")
)

func muted(text string) string {
	return lipgloss.NewStyle().Foreground(browseMuted).Render(text)
}

func accent(text string) string {
	return lipgloss.NewStyle().Foreground(browseAccent).Bold(true).Render(text)
}

func styleInput(input *textinput.Model) {
	styles := input.Styles()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(browseText).Background(panelBackground)
	styles.Focused.Prompt = styles.Focused.Text.Foreground(browseAccent)
	styles.Focused.Placeholder = styles.Focused.Text.Foreground(browseMuted)
	styles.Focused.Suggestion = styles.Focused.Placeholder
	styles.Blurred = styles.Focused
	styles.Blurred.Prompt = styles.Focused.Prompt.Foreground(browseMuted)
	styles.Cursor.Color = browseAccent
	input.SetStyles(styles)
}

// framedView reserves a title and footer, keeping every row within the terminal.
// Callers provide at most height-6 content rows; extra room stays on the surface.
func framedView(title string, rows []string, footer string, width, height int) string {
	width, height = max(8, width), max(7, height)
	inner := width - 6
	border := lipgloss.NewStyle().Foreground(browseAccent).Background(panelBackground)
	base := lipgloss.NewStyle().Foreground(browseText).Background(panelBackground)
	row := func(text string) string {
		text = ansi.Truncate(text, inner, "…")
		body := "  " + text + strings.Repeat(" ", max(0, inner-ansi.StringWidth(text))) + "  "
		return border.Render("│") + renderWithBaseColors(base, body) + border.Render("│")
	}
	lines := []string{border.Render("╭" + strings.Repeat("─", width-2) + "╮"), row(accent(title)), row("")}
	for i := 0; i < height-6; i++ {
		text := ""
		if i < len(rows) {
			text = rows[i]
		}
		lines = append(lines, row(text))
	}
	lines = append(lines, row(muted(strings.Repeat("─", inner))), row(muted(footer)), border.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	return strings.Join(lines, "\n")
}

func (m *Model) modalWidth() int { return min(78, m.Width-2) }

func (m *Model) modalPageHeight() int { return max(1, m.Height-8) }

func (m *Model) modalView(title string, rows []string, footer string) string {
	height := min(m.Height-2, len(rows)+6)
	card := framedView(title, rows, footer, m.modalWidth(), height)
	return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, card,
		lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Background(browseBackground)))
}

func (m *Model) dialogLines() []string {
	return strings.Split(ansi.Hardwrap(files.Safe(m.Dialog), max(1, m.modalWidth()-6), true), "\n")
}

func (m *Model) scrollDialog(delta int) {
	last := max(0, len(m.dialogLines())-m.modalPageHeight())
	m.DialogScroll = min(last, max(0, m.DialogScroll+delta))
}
