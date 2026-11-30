package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const shortcutHelp = `Navigation
1 / 2 / 3  Focus Applications / Files / Preview
Tab / h / l  Switch panel
Shift+Tab  Previous panel
j / k / ↑ / ↓  Move selection / scroll preview
PgDn / PgUp  Preview page

Actions
/  Search
e  Edit configuration
r  Rescan configurations
c  Open catalog
Ctrl+O  Open app configuration

General
?  Scan details
Ctrl+K  Keyboard shortcuts
Esc / q / Enter  Close dialog
q  Quit browsing
Ctrl+C  Quit from any screen

Search
Tab / Shift+Tab  Switch Pathname / Content
Up / Down  Select a result and update its preview
Enter  Open the selected search result in browsing
Ctrl+E  Edit the selected search result
Esc  Return to browsing
Regex examples: \bword\b whole word, (?i)word ignore case

Catalog
a  Add a registration
e  Edit the selected registration
d  Remove the selected registration after confirmation
j / Down, k / Up  Select a registration
Esc / q  Return to browsing

Dialogs
y  Confirm the displayed removal
Enter / Esc / q  Dismiss or cancel
j / Down, k / Up  Scroll a long message

Shortcut list
j / Down, k / Up  Scroll shortcuts
PgDn / PgUp  Scroll one screen
Home / End  First/last shortcuts
Enter / Esc / q  Close shortcuts

Text input
Ctrl+A / Home, End  Start/end of input
Left / Right, Ctrl+F  Move the cursor
Ctrl+B  Move left in search (select built-in in forms)
Alt+Left / Ctrl+Left / Alt+B  Previous word
Alt+Right / Ctrl+Right / Alt+F  Next word
Alt+Backspace / Ctrl+W / Ctrl+Backspace  Delete previous word
Alt+Delete / Alt+D / Ctrl+Delete  Delete next word
Ctrl+U  Delete text before the cursor
Backspace / Shift+Backspace / Ctrl+H  Delete previous character
Delete  Delete next character (Ctrl+D also works in search)

Catalog form
Tab / Enter, Shift+Tab  Next/previous field
Ctrl+B  Select a built-in application or custom ID
Ctrl+N  Add a path field
Ctrl+R  Toggle replace_paths (false extends defaults)
Ctrl+D  Toggle enabled (false disables discovery)
Esc  Cancel the draft
Printable characters  Type text, including h/l/j/k/q
Ctrl+A / Home, Ctrl+E / End  Move to start/end of input
Left / Right  Move the input cursor
Backspace / Delete  Delete input text
Ctrl+S  Save the registration`

func (m *Model) helpLines() []string {
	width := max(1, m.modalWidth()-6)
	var rows []string
	for _, section := range strings.Split(shortcutHelp, "\n\n") {
		if len(rows) > 0 {
			rows = append(rows, muted(strings.Repeat("─", width)), "")
		}
		lines := strings.Split(section, "\n")
		rows = append(rows, accent(lines[0]))
		for _, line := range lines[1:] {
			key, description, ok := strings.Cut(line, "  ")
			if !ok {
				rows = append(rows, strings.Split(ansi.Hardwrap(line, width, true), "\n")...)
				continue
			}
			badge := lipgloss.NewStyle().Foreground(browseText).Background(keyBackground).Bold(true).Render(" " + key + " ")
			if ansi.StringWidth(badge)+ansi.StringWidth(description)+2 <= width {
				rows = append(rows, alignEnds(badge, description, width))
			} else {
				rows = append(rows, strings.Split(ansi.Hardwrap(badge, width, true), "\n")...)
				rows = append(rows, strings.Split(ansi.Hardwrap(description, width, true), "\n")...)
			}
		}
	}
	return rows
}
func (m *Model) helpView() string {
	lines := m.helpLines()
	height := m.modalPageHeight()
	start := min(m.HelpScroll, max(0, len(lines)-height))
	footer := "Esc / q / Ctrl+K close · j/k scroll"
	if m.modalWidth() < 50 {
		footer = "Esc/q close · j/k scroll"
	}
	visible := lines[start:min(len(lines), start+height)]
	// A section divider at the viewport edge would duplicate the footer rule.
	for len(visible) > 1 && strings.Trim(ansi.Strip(visible[len(visible)-1]), "─ ") == "" {
		visible = visible[:len(visible)-1]
	}
	return m.modalView("Keyboard shortcuts", visible, footer)
}
func (m *Model) helpUpdate(key string) (tea.Model, tea.Cmd) {
	last := max(0, len(m.helpLines())-m.modalPageHeight())
	switch key {
	case "esc", "q", "enter":
		m.HelpOpen = false
	case "j", "down":
		m.HelpScroll = min(last, m.HelpScroll+1)
	case "k", "up":
		m.HelpScroll = max(0, m.HelpScroll-1)
	case "pgdown":
		m.HelpScroll = min(last, m.HelpScroll+m.modalPageHeight())
	case "pgup":
		m.HelpScroll = max(0, m.HelpScroll-m.modalPageHeight())
	case "home":
		m.HelpScroll = 0
	case "end":
		m.HelpScroll = last
	}
	return m, nil
}
