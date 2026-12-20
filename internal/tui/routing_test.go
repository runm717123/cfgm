package tui

import (
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/files"
)

func TestEnvironmentFormKeepsInputWhileHelpOpensAndCloses(t *testing.T) {
	m := environmentFixture(t)
	envKey(m, 'a')
	envKey(m, 'o', tea.ModCtrl)
	envKey(m, 't', tea.ModCtrl)
	if m.OpeningConfig || m.Mode != EnvironmentVariables || m.Env.Form == nil {
		t.Fatal("global shortcuts interrupted the environment form")
	}
	envKey(m, 'k', tea.ModCtrl)
	if !strings.Contains(ansi.Strip(m.View().Content), "Keyboard shortcuts") {
		t.Fatal("help was not displayed above the form")
	}
	envKey(m, 'q')
	if m.HelpOpen || m.Env.Form == nil || m.Env.Form.Name.Value() != "" {
		t.Fatal("closing help changed the underlying form")
	}
	envKey(m, 'q')
	if m.Env.Form.Name.Value() != "q" {
		t.Fatal("q was not passed to the form after help closed")
	}
}

func TestEnvironmentDeleteConfirmationKeepsItsShortcutPriority(t *testing.T) {
	m := environmentFixture(t)
	envKey(m, 'd')
	if m.Env.Deleting == nil {
		t.Fatal("delete confirmation did not open")
	}
	envKey(m, 'o', tea.ModCtrl)
	envKey(m, 't', tea.ModCtrl)
	if m.OpeningConfig || m.Mode != EnvironmentVariables || m.Env.Deleting == nil {
		t.Fatal("global shortcuts interrupted delete confirmation")
	}
	envKey(m, 'q')
	if m.Env.Deleting != nil || m.Mode != EnvironmentVariables {
		t.Fatal("q did not cancel only the delete confirmation")
	}
}

func TestEnvironmentFormKeepsKeyboardPriorityWhenDialogIsPresent(t *testing.T) {
	m := environmentFixture(t)
	envKey(m, 'a')
	m.Dialog = "Existing diagnostic"
	if !strings.Contains(ansi.Strip(m.View().Content), "Existing diagnostic") {
		t.Fatal("dialog was not displayed above environment")
	}
	envKey(m, 'q')
	if m.Dialog == "" || m.Env.Form == nil || m.Env.Form.Name.Value() != "q" {
		t.Fatal("dialog interrupted the environment form's keyboard handling")
	}
}

func TestPasteStillReachesSearchWhileHelpIsOpen(t *testing.T) {
	m := browseFixture()
	t.Cleanup(m.Close)
	m.Searching = true
	m.Search.Focus()
	m.HelpOpen = true
	m.Update(tea.PasteMsg{Content: "pasted query"})
	if !m.HelpOpen || m.Search.Value() != "pasted query" {
		t.Fatal("help changed paste delivery to the underlying search input")
	}
}

func TestOpeningConfigBlocksInputButAllowsHelp(t *testing.T) {
	m := browseFixture()
	t.Cleanup(m.Close)
	m.OpeningConfig = true
	m.HelpOpen = true
	if !strings.Contains(ansi.Strip(m.View().Content), "Keyboard shortcuts") {
		t.Fatal("help did not appear above the config-opening message")
	}
	if m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("config opening enabled mouse input through help")
	}
	mouseWheel(m, image.Pt(10, 5), tea.MouseWheelDown)
	if m.HelpScroll != 0 {
		t.Fatal("mouse input was handled while opening config")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !strings.Contains(ansi.Strip(m.View().Content), "Opening your config") {
		t.Fatal("closing help did not reveal the config-opening message")
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil || !m.OpeningConfig {
		t.Fatal("q interrupted config opening")
	}
	m.Update(tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl})
	if m.Mode == EnvironmentVariables {
		t.Fatal("view switching interrupted config opening")
	}
}

func TestDialogMouseScrollingDoesNotReachEnvironmentOrConfigurations(t *testing.T) {
	m := environmentFixture(t)
	m.Dialog = strings.Repeat("dialog line\n", 80)
	m.FileIndex, m.Focus, m.Scroll = 1, 1, 3
	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("dialog above environment lost mouse scrolling")
	}
	mouseWheel(m, image.Pt(10, 5), tea.MouseWheelDown)
	if m.DialogScroll != 1 || m.FileIndex != 1 || m.Focus != 1 || m.Scroll != 3 {
		t.Fatal("dialog wheel input changed underlying configuration state")
	}
	mouseClick(m, image.Pt(10, 5))
	if m.FileIndex != 1 || m.Focus != 1 {
		t.Fatal("dialog click reached the underlying configuration view")
	}
	envKey(m, 'q')
	if m.Dialog != "" || m.DialogScroll != 0 || m.Mode != EnvironmentVariables || m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("dismissing the dialog did not restore environment input rules")
	}
}

func TestBackgroundPreviewUpdatesWhileHelpIsOpen(t *testing.T) {
	m := browseFixture()
	t.Cleanup(m.Close)
	m.HelpOpen = true
	m.Update(previewMsg{Generation: m.Generation, Page: files.Page{Plain: "updated behind help", Status: files.Available}})
	if m.Preview.Plain != "updated behind help" || !m.HelpOpen {
		t.Fatal("help interrupted a background preview update")
	}
}

func TestGlobalQuitWorksFromFormsAndResizeGuidance(t *testing.T) {
	for _, small := range []bool{false, true} {
		m := environmentFixture(t)
		envKey(m, 'a')
		key := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
		if small {
			m.Update(tea.WindowSizeMsg{Width: 20, Height: 3})
			key = tea.KeyPressMsg{Code: 'q', Text: "q"}
		}
		_, cmd := m.Update(key)
		if cmd == nil {
			t.Fatal("global quit was captured by the environment form")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatal("global quit did not issue a quit message")
		}
	}
}
