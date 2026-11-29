package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const shortcutHelp = `GENERAL
Ctrl+O  Create/open your cfgm config in your editor
Ctrl+K  Show/close this shortcut list
Ctrl+C  Quit from any screen

BROWSING
Tab / l  Next panel
Shift+Tab / h  Previous panel
j / Down, k / Up  Select an application/file or scroll preview
PgDn / PgUp  Next/previous preview page
/  Open regex search (pathname by default)
e  Open the selected configuration in your editor
c  Manage saved catalog registrations
r  Reload settings and rescan configuration directories
?  Read discovery and catalog diagnostics
q  Quit browsing (also works in resize guidance)

SEARCH
Tab / Shift+Tab  Switch Pathname / Content
Up / Down  Select a result and update its preview
Enter  Open the selected search result in browsing
Ctrl+E  Edit the selected search result
Esc  Return to browsing
Regex examples: \bword\b whole word, (?i)word ignore case

CATALOG LIST
a  Add a registration
e  Edit the selected registration
d  Remove the selected registration after confirmation
j / Down, k / Up  Select a registration
Esc  Return to browsing

DIALOGS
y  Confirm the displayed removal
Enter / Esc  Dismiss or cancel
j / Down, k / Up  Scroll a long message

SHORTCUT LIST
j / Down, k / Up  Scroll shortcuts
PgDn / PgUp  Scroll one screen
Home / End  First/last shortcuts
Enter / Esc  Close shortcuts

TEXT INPUT (SEARCH AND FORMS)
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
Ctrl+V  Paste text

CATALOG FORM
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
	return strings.Split(ansi.Hardwrap(shortcutHelp, max(1, m.Width), true), "\n")
}
func (m *Model) helpView() string {
	lines := m.helpLines()
	height := max(1, m.Height-3)
	start := min(m.HelpScroll, max(0, len(lines)-height))
	return "Keyboard shortcuts\n" + strings.Join(lines[start:min(len(lines), start+height)], "\n") + "\n" + clipLines("j/k scroll · Esc close", m.Width)
}
func (m *Model) helpUpdate(key string) (tea.Model, tea.Cmd) {
	last := max(0, len(m.helpLines())-max(1, m.Height-3))
	switch key {
	case "esc", "enter":
		m.HelpOpen = false
	case "j", "down":
		m.HelpScroll = min(last, m.HelpScroll+1)
	case "k", "up":
		m.HelpScroll = max(0, m.HelpScroll-1)
	case "pgdown":
		m.HelpScroll = min(last, m.HelpScroll+max(1, m.Height-3))
	case "pgup":
		m.HelpScroll = max(0, m.HelpScroll-max(1, m.Height-3))
	case "home":
		m.HelpScroll = 0
	case "end":
		m.HelpScroll = last
	}
	return m, nil
}
