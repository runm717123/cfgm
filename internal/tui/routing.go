package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// A screen identifies what is displayed, not a separate copy of its state.
// The existing Model fields retain search input, selections, and open forms.
type screen int

const (
	configurationScreen screen = iota
	searchScreen
	environmentScreen
	dialogScreen
	openingConfigScreen
	helpScreen
)

// visibleScreen owns display precedence. Input normally follows this order;
// the exceptions for shortcuts, forms, and mouse support are kept below.
func (m *Model) visibleScreen() screen {
	switch {
	case m.HelpOpen:
		return helpScreen
	case m.OpeningConfig:
		return openingConfigScreen
	case m.Dialog != "":
		return dialogScreen
	case m.Searching:
		return searchScreen
	case m.EnvironmentOpen:
		return environmentScreen
	default:
		return configurationScreen
	}
}

func (m *Model) screenFits() bool { return m.Width >= 28 && m.Height >= 10 }

func (m *Model) View() tea.View {
	var content string
	if !m.screenFits() {
		style := lipgloss.NewStyle().Foreground(browseAccent).Background(browseBackground).
			Width(max(1, m.Width)).Height(max(1, m.Height)).MaxHeight(max(1, m.Height))
		content = style.Render(clipLines("Resize terminal to at least 28 × 10\nq quit · ctrl+c quit", m.Width))
	} else {
		content = m.screenView()
	}
	v := tea.NewView(content)
	v.AltScreen = true
	if m.mouseEnabled() {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (m *Model) screenView() string {
	switch m.visibleScreen() {
	case helpScreen:
		return m.helpView()
	case openingConfigScreen:
		return m.modalView("Config Manager", []string{accent("Opening your config…"), muted("Returning from the editor reloads discovery.")}, "Ctrl+C quit")
	case dialogScreen:
		body := m.dialogLines()
		start := min(m.DialogScroll, max(0, len(body)-m.modalPageHeight()))
		return m.modalView("Config Manager", body[start:min(len(body), start+m.modalPageHeight())], "Enter/Esc/q dismiss · j/k scroll · Ctrl+C quit")
	case searchScreen:
		return m.searchView()
	case environmentScreen:
		return m.environmentView()
	default:
		return m.browseLayout()
	}
}

// Background results and resize messages are handled by Update before routing.
func (m *Model) routeInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.keyUpdate(msg)
	case tea.MouseMsg:
		return m, m.mouseUpdate(msg)
	default:
		// Preserve delivery of paste and cursor messages to the underlying input,
		// including while help is open. These are not keyboard shortcuts.
		if m.EnvironmentOpen {
			return m.environmentUpdate(msg)
		}
		if m.Searching {
			return m.searchUpdate(msg)
		}
		return m, nil
	}
}

func (m *Model) keyUpdate(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" || (key == "q" && !m.screenFits()) {
		m.Close()
		return m, tea.Quit
	}
	if key == "ctrl+k" {
		m.HelpOpen = !m.HelpOpen
		m.HelpScroll = 0
		return m, nil
	}

	current := m.visibleScreen()
	switch current {
	case helpScreen:
		return m.helpUpdate(key)
	case openingConfigScreen:
		return m, nil
	}

	// Environment forms and delete confirmations capture shortcuts before
	// Ctrl+O or dialogs. Help and global quit remain available above them.
	if m.EnvironmentOpen && (m.Env.Form != nil || m.Env.Deleting != nil) {
		return m.environmentUpdate(msg)
	}
	if key == "ctrl+o" {
		m.Dialog = ""
		m.DialogScroll = 0
		return m, m.openConfig()
	}
	switch current {
	case dialogScreen:
		return m.dialogUpdate(key)
	case searchScreen:
		return m.searchUpdate(msg)
	}

	// View switching is available in browsing, after overlays and search have
	// had a chance to consume the key.
	if key == "ctrl+t" {
		m.EnvironmentOpen = !m.EnvironmentOpen
		if m.EnvironmentOpen && m.Environment == nil {
			m.Dialog = "Environment variable management is available on Linux AMD64."
		}
		return m, nil
	}
	if current == environmentScreen {
		return m.environmentUpdate(msg)
	}
	return m.browseUpdate(key)
}

func (m *Model) dialogUpdate(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		m.scrollDialog(1)
	case "k", "up":
		m.scrollDialog(-1)
	case "esc", "q", "enter":
		m.Dialog = ""
		m.DialogScroll = 0
	}
	return m, nil
}

// Use the same mouse policy for terminal reporting and incoming events.
func (m *Model) mouseEnabled() bool {
	if !m.screenFits() || m.OpeningConfig {
		return false
	}
	// Environment controls are keyboard-only; help and dialogs above them
	// still support mouse scrolling.
	if m.EnvironmentOpen && !m.HelpOpen && m.Dialog == "" {
		return false
	}
	return true
}

func (m *Model) mouseUpdate(msg tea.MouseMsg) tea.Cmd {
	if !m.mouseEnabled() {
		return nil
	}
	mouse := msg.Mouse()
	point := image.Pt(mouse.X, mouse.Y)
	if !point.In(image.Rect(0, 0, m.Width, m.Height)) {
		return nil
	}
	current := m.visibleScreen()
	switch msg.(type) {
	case tea.MouseClickMsg:
		if mouse.Button != tea.MouseLeft {
			return nil
		}
		switch current {
		case searchScreen:
			return m.clickSearch(point)
		case configurationScreen:
			return m.clickBrowse(point)
		}
	case tea.MouseWheelMsg:
		var delta int
		switch mouse.Button {
		case tea.MouseWheelUp:
			delta = -1
		case tea.MouseWheelDown:
			delta = 1
		default:
			return nil
		}
		switch current {
		case helpScreen:
			m.scrollHelp(delta)
		case dialogScreen:
			m.scrollDialog(delta)
		case searchScreen:
			return m.scrollSearch(point, delta)
		case configurationScreen:
			return m.scrollBrowse(point, delta)
		}
	}
	return nil
}
