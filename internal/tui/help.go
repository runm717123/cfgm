package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const shortcutHelp = `Configuration browser
1 / 2  Focus the tree / preview
Tab / Shift+Tab  Switch between tree and preview
Ctrl+T  Cycle Configurations / Environment Variables / AI Agent Configuration
j / k / ↑ / ↓  Move through the tree or scroll preview
h / ←  Move to the parent app, then the previous app
l / →  Jump to the next app in the tree
PgDn / PgUp  Preview page
Click  Focus a pane or select a tree row
Mouse wheel  Move selection or scroll preview

Actions
/  Search
e  Edit the selected file
r  Rescan the current view
Ctrl+O  Open cfgm configuration

General
?  Scan details
Ctrl+K  Keyboard shortcuts
Esc / q / Enter  Close dialog
q  Quit browsing
Ctrl+C  Quit from any screen

AI Agent Configuration
Enter / l / →  Expand a branch or select its first child
h / ←  Collapse a branch or select its parent
e / Ctrl+E  Plugin files are read-only

Environment Variables
1 / 2 / 3  Focus Scopes / Variables / Details
Tab / l, Shift+Tab / h  Next / previous panel
/  Filter variable names (case-insensitive literal)
Enter / Esc  Apply / clear name filter
a / e / d  Add / edit / delete variable
c  Copy value through terminal clipboard (OSC 52)
r  Reload stored variables; retain session edits
j / k / PgDn / PgUp  Scroll details
System  Read-only /etc/environment assignments

Environment form
Tab / Shift+Tab  Next / previous field
Left / Right / Space  Select Session / User scope
Ctrl+S  Save variable
Enter  Newline in Value; save in other fields
Esc  Cancel without saving
y / Esc  Confirm / cancel deletion

Search
Tab / Shift+Tab  Switch Pathname / Content
Up / Down  Select a result and update its preview
Click  Switch search mode or select a result
Enter  Open the selected search result in browsing
Ctrl+E  Edit the selected search result
Esc  Return to browsing
Regex examples: \bword\b whole word, (?i)word ignore case

Dialogs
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
Ctrl+B  Move left
Alt+Left / Ctrl+Left / Alt+B  Previous word
Alt+Right / Ctrl+Right / Alt+F  Next word
Alt+Backspace / Ctrl+W / Ctrl+Backspace  Delete previous word
Alt+Delete / Alt+D / Ctrl+Delete  Delete next word
Ctrl+U  Delete text before the cursor
Backspace / Shift+Backspace / Ctrl+H  Delete previous character
Delete / Ctrl+D  Delete next character`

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
	switch key {
	case "esc", "q", "enter":
		m.HelpOpen = false
	case "j", "down":
		m.scrollHelp(1)
	case "k", "up":
		m.scrollHelp(-1)
	case "pgdown":
		m.scrollHelp(m.modalPageHeight())
	case "pgup":
		m.scrollHelp(-m.modalPageHeight())
	case "home":
		m.HelpScroll = 0
	case "end":
		m.HelpScroll = m.lastHelpRow()
	}
	return m, nil
}

func (m *Model) scrollHelp(delta int) {
	m.HelpScroll = min(m.lastHelpRow(), max(0, m.HelpScroll+delta))
}

func (m *Model) lastHelpRow() int { return max(0, len(m.helpLines())-m.modalPageHeight()) }
