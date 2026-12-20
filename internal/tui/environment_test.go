package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/environment"
)

func environmentFixture(t *testing.T) *Model {
	t.Helper()
	m := browseFixture()
	m.Environment = environment.New(filepath.Join(t.TempDir(), "environment.json"), []string{"EDITOR=vi", "EMPTY=", "TOKEN=visible-personal-value"})
	m.Environment.SystemValues = map[string]string{"SYSTEM_ONLY": "read only"}
	m.Width, m.Height = 140, 35
	m.Update(tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl})
	t.Cleanup(m.Close)
	return m
}

func envKey(m *Model, code rune, mod ...tea.KeyMod) tea.Cmd {
	key := tea.KeyPressMsg{Code: code}
	if len(mod) > 0 {
		key.Mod = mod[0]
	}
	if code >= 32 && code <= 126 && len(mod) == 0 {
		key.Text = string(code)
	}
	_, cmd := m.Update(key)
	return cmd
}

func envPaste(m *Model, text string) { m.Update(tea.PasteMsg{Content: text}) }

func TestEnvironmentViewPreservesConfigurationSelectionAndSearch(t *testing.T) {
	m := environmentFixture(t)
	m.Focus, m.FileIndex = 1, 1
	envKey(m, '2')
	envKey(m, '/')
	envPaste(m, "ToKeN")
	if got := m.environmentVariables(); len(got) != 1 || got[0].Name != "TOKEN" {
		t.Fatalf("filtered = %#v", got)
	}
	envKey(m, 'k', tea.ModCtrl)
	if !m.HelpOpen {
		t.Fatal("help did not open above environment search")
	}
	envKey(m, tea.KeyEscape)
	if !m.Env.Searching || m.Env.Query.Value() != "ToKeN" {
		t.Fatal("help lost environment filter")
	}
	envKey(m, tea.KeyEnter)
	if m.Env.Searching || m.Env.Focus != 1 {
		t.Fatal("Enter did not apply name search")
	}
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"Environment Variables", "1 Scopes", "2 Variables", "3 Details", "TOKEN", "visible-personal-value"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q in %s", want, view)
		}
	}
	if cmd := envKey(m, 'c'); cmd == nil || fmt.Sprint(cmd()) != "visible-personal-value" {
		t.Fatal("copy did not use the selected raw value")
	}
	envKey(m, 't', tea.ModCtrl)
	if m.Mode != Configurations || m.Focus != 1 || m.FileIndex != 1 {
		t.Fatal("switching views lost configuration selection")
	}
	envKey(m, 't', tea.ModCtrl)
	if m.Env.Query.Value() != "ToKeN" {
		t.Fatal("switching views lost environment state")
	}
	envKey(m, tea.KeyEscape)
	if len(m.environmentVariables()) != 3 {
		t.Fatal("Esc did not clear filter")
	}
}

func TestEnvironmentAddEditCancelAndDelete(t *testing.T) {
	m := environmentFixture(t)
	envKey(m, 'a')
	envPaste(m, "NEW_VARIABLE")
	envKey(m, tea.KeyTab)
	envPaste(m, "first\nsecond 'quoted' $HOME")
	envKey(m, 's', tea.ModCtrl)
	if m.Env.Form != nil {
		t.Fatalf("save failed: %s", m.Env.Form.Error)
	}
	if value, ok := m.Environment.Get(environment.Session, "NEW_VARIABLE"); !ok || value != "first\nsecond 'quoted' $HOME" {
		t.Fatalf("added value = %q, %v", value, ok)
	}
	envKey(m, 'e')
	if m.Env.Form == nil || !m.Env.Form.Editing || m.Env.Form.Focus != 1 {
		t.Fatal("Edit did not focus the value")
	}
	envPaste(m, "CANCELLED")
	envKey(m, tea.KeyEscape)
	if value, _ := m.Environment.Get(environment.Session, "NEW_VARIABLE"); strings.Contains(value, "CANCELLED") {
		t.Fatal("cancel changed a variable")
	}
	envKey(m, 'e')
	m.Env.Form.Value.SetValue("edited")
	envKey(m, 's', tea.ModCtrl)
	if value, _ := m.Environment.Get(environment.Session, "NEW_VARIABLE"); value != "edited" {
		t.Fatalf("edited value = %q", value)
	}
	envKey(m, 'd')
	envKey(m, tea.KeyEnter)
	if m.Env.Deleting == nil {
		t.Fatal("Enter should not confirm a destructive action")
	}
	envKey(m, tea.KeyEscape)
	if _, ok := m.Environment.Get(environment.Session, "NEW_VARIABLE"); !ok {
		t.Fatal("cancelled delete removed value")
	}
	envKey(m, 'd')
	envKey(m, 'y')
	if _, ok := m.Environment.Get(environment.Session, "NEW_VARIABLE"); ok {
		t.Fatal("confirmed delete did not remove value")
	}
}

func TestEnvironmentEditCanChangeScope(t *testing.T) {
	m := environmentFixture(t)
	m.Env.Query.SetValue("TOKEN")
	envKey(m, 'e')
	if m.Env.Form == nil || m.Env.Form.Focus != 1 {
		t.Fatal("edit did not start on the value field")
	}
	m.Env.Form.Value.SetValue("edited while changing scope")
	envKey(m, tea.KeyTab)
	if m.Env.Form.Focus != 2 {
		t.Fatal("Tab did not focus scope")
	}
	envKey(m, tea.KeyRight)
	if m.Env.Form.Scope != environment.User {
		t.Fatal("Right arrow did not change edit scope from Session to User")
	}
	envKey(m, 's', tea.ModCtrl)
	if m.Env.Form != nil {
		t.Fatalf("scope change failed: %s", m.Env.Form.Error)
	}
	for _, scope := range []environment.Scope{environment.User, environment.Session} {
		if value, ok := m.Environment.Get(scope, "TOKEN"); !ok || value != "edited while changing scope" {
			t.Fatalf("%s value = %q, %v", scope, value, ok)
		}
	}
	reopened := environment.New(m.Environment.Store.Path, nil)
	if value, _ := reopened.Get(environment.User, "TOKEN"); value != "edited while changing scope" {
		t.Fatal("new user scope was not persisted")
	}
	// Editing the persistent entry back to Session removes its persistence,
	// retaining the value for this session and its launching shell.
	envKey(m, 'e')
	envKey(m, tea.KeyTab)
	envKey(m, tea.KeyLeft)
	if m.Env.Form.Scope != environment.Session {
		t.Fatal("Left arrow did not change edit scope from User to Session")
	}
	envKey(m, 's', tea.ModCtrl)
	if m.Env.Form != nil {
		t.Fatalf("scope change back failed: %s", m.Env.Form.Error)
	}
	if value, _ := m.Environment.Get(environment.Session, "TOKEN"); value != "edited while changing scope" {
		t.Fatal("changing scope lost the session value")
	}
	reopened.Reload()
	if _, ok := reopened.Get(environment.User, "TOKEN"); ok {
		t.Fatal("changing to Session left the variable persistent")
	}
}

func TestEnvironmentEditScopeCancelAndConflict(t *testing.T) {
	m := environmentFixture(t)
	m.Env.Query.SetValue("TOKEN")
	envKey(m, 'e')
	envKey(m, tea.KeyTab)
	envKey(m, tea.KeyRight)
	envKey(m, tea.KeyEscape)
	if _, exists := m.Environment.Get(environment.User, "TOKEN"); exists {
		t.Fatal("cancel persisted a scope change")
	}
	if value, _ := m.Environment.Get(environment.Session, "TOKEN"); value != "visible-personal-value" {
		t.Fatal("cancel modified the original value")
	}
	if err := m.Environment.Save(environment.User, "TOKEN", "different persistent value", false); err != nil {
		t.Fatal(err)
	}
	envKey(m, 'e')
	envKey(m, tea.KeyTab)
	envKey(m, tea.KeyRight)
	envKey(m, 's', tea.ModCtrl)
	if m.Env.Form == nil || !strings.Contains(m.Env.Form.Error, "different value") {
		t.Fatal("conflicting destination did not keep form open with an error")
	}
	if value, _ := m.Environment.Get(environment.User, "TOKEN"); value != "different persistent value" {
		t.Fatal("scope edit overwrote a conflicting destination")
	}
}

func TestEnvironmentScopeKeysWorkInAddAndEdit(t *testing.T) {
	for _, edit := range []bool{false, true} {
		for _, key := range []rune{tea.KeyLeft, tea.KeyRight, tea.KeyUp, tea.KeyDown, tea.KeySpace} {
			t.Run(fmt.Sprintf("edit=%t/key=%s", edit, tea.KeyPressMsg{Code: key}.String()), func(t *testing.T) {
				m := environmentFixture(t)
				m.Env.Query.SetValue("TOKEN")
				if edit {
					envKey(m, 'e')
				} else {
					envKey(m, 'a')
					envKey(m, tea.KeyTab)
				}
				envKey(m, tea.KeyTab)
				if m.Env.Form.Focus != 2 {
					t.Fatal("scope was not focused")
				}
				envKey(m, key)
				if m.Env.Form.Scope != environment.User {
					t.Fatal("scope key did not select User")
				}
				envKey(m, key)
				if m.Env.Form.Scope != environment.Session {
					t.Fatal("scope key did not select Session")
				}
			})
		}
	}
}

func TestEnvironmentUserFormValidationAndReadonlySystem(t *testing.T) {
	m := environmentFixture(t)
	envKey(m, 'a')
	envPaste(m, "1BAD")
	envKey(m, 's', tea.ModCtrl)
	if m.Env.Form == nil || m.Env.Form.Error == "" {
		t.Fatal("invalid name did not keep the form open")
	}
	m.Env.Form.Name.SetValue("PERSISTENT")
	envKey(m, tea.KeyTab)
	envPaste(m, "saved")
	envKey(m, tea.KeyTab)
	envKey(m, tea.KeyRight)
	envKey(m, tea.KeyEnter)
	if m.Env.Form != nil || m.Env.Scope != environment.User {
		t.Fatal("scope selection did not save persistent user variable")
	}
	reopened := environment.New(m.Environment.Store.Path, nil)
	if value, ok := reopened.Get(environment.User, "PERSISTENT"); !ok || value != "saved" {
		t.Fatalf("persistent variable = %q, %v", value, ok)
	}
	envKey(m, '1')
	envKey(m, tea.KeyDown)
	if m.Env.Scope != environment.System {
		t.Fatal("scope navigation did not select System")
	}
	for _, key := range []rune{'a', 'e', 'd'} {
		envKey(m, key)
		if !strings.Contains(m.Dialog, "read-only") || m.Env.Form != nil || m.Env.Deleting != nil {
			t.Fatalf("System action %c was not read-only", key)
		}
		envKey(m, tea.KeyEscape)
	}
	// All shows separate entries rather than guessing provenance from equal values.
	envKey(m, tea.KeyDown)
	if m.Env.Scope != environment.All || len(m.environmentVariables()) != 5 {
		t.Fatal("All variables lost scope entries")
	}
}

func TestEnvironmentSpecialValuesSurviveUnchangedEdit(t *testing.T) {
	m := environmentFixture(t)
	for _, value := range []string{"", "tab\tcarriage\rcontrol\x1b", strings.Repeat("line\n", 110)} {
		if err := m.Environment.Save(environment.Session, "SPECIAL", value, true); err != nil {
			t.Fatal(err)
		}
		m.Env.Scope = environment.Session
		m.Env.Query.SetValue("SPECIAL")
		m.Env.Index = 0
		envKey(m, 'e')
		envKey(m, 's', tea.ModCtrl)
		if m.Env.Form != nil {
			t.Fatalf("save failed: %s", m.Env.Form.Error)
		}
		if got, _ := m.Environment.Get(environment.Session, "SPECIAL"); got != value {
			t.Fatalf("unchanged edit corrupted %q into %q", value, got)
		}
	}
}

func TestEnvironmentReloadRetainsSessionAndReportsMalformedStore(t *testing.T) {
	m := environmentFixture(t)
	m.Environment.Save(environment.Session, "LOCAL", "kept", false)
	os.WriteFile(m.Environment.Store.Path, []byte(`{"EXTERNAL":"loaded"}`), 0600)
	envKey(m, 'r')
	if value, _ := m.Environment.Get(environment.User, "EXTERNAL"); value != "loaded" {
		t.Fatal("reload did not load external user edit")
	}
	if value, _ := m.Environment.Get(environment.Session, "LOCAL"); value != "kept" {
		t.Fatal("reload lost session edit")
	}
	os.WriteFile(m.Environment.Store.Path, []byte("{broken"), 0600)
	envKey(m, 'r')
	if !strings.Contains(ansi.Strip(m.View().Content), "User:") {
		t.Fatal("reload failure was not visible")
	}
}

func TestEnvironmentLayoutFitsTerminal(t *testing.T) {
	m := environmentFixture(t)
	m.Environment.Save(environment.Session, "LONG", strings.Repeat("配置 long value\n", 50)+"\x1b[2J", false)
	for _, width := range []int{28, 35, 60, 89, 90, 100, 140} {
		for _, height := range []int{10, 12, 20, 40} {
			for focus := 0; focus < 3; focus++ {
				m.Update(tea.WindowSizeMsg{Width: width, Height: height})
				m.Env.Focus = focus
				for _, screen := range []string{"browse", "search", "add", "edit", "delete"} {
					t.Run(fmt.Sprintf("%dx%d/%d/%s", width, height, focus, screen), func(t *testing.T) {
						m.Env.Form, m.Env.Deleting, m.Env.Searching = nil, nil, false
						switch screen {
						case "search":
							envKey(m, '/')
						case "add":
							m.startEnvironmentForm(false)
						case "edit":
							m.startEnvironmentForm(true)
						case "delete":
							envKey(m, 'd')
						}
						view := ansi.Strip(m.View().Content)
						lines := strings.Split(view, "\n")
						if len(lines) > height {
							t.Fatalf("%d rows exceed %d:\n%s", len(lines), height, view)
						}
						for _, line := range lines {
							if ansi.StringWidth(line) > width {
								t.Fatalf("row exceeds %d: %q", width, line)
							}
						}
					})
				}
			}
		}
	}
}

func TestEnvironmentSessionChangesReachEditorCommands(t *testing.T) {
	m := environmentFixture(t)
	m.Environment.Save(environment.Session, "VISUAL", "/tmp/session-editor", false)
	m.Environment.Save(environment.Session, "CFGM_CHILD", "session value", false)
	for _, command := range [][]string{m.EditorCommand().Args, m.ConfigEditorCommand().Args} {
		if command[0] != "/tmp/session-editor" {
			t.Fatalf("editor = %v", command)
		}
	}
	for _, values := range [][]string{m.EditorCommand().Env, m.ConfigEditorCommand().Env} {
		if !strings.Contains(strings.Join(values, "\n"), "CFGM_CHILD=session value") {
			t.Fatal("session edits did not reach editor subprocess")
		}
	}
}

func TestEnvironmentShowsIntegrationStateAndSessionSaveLifetime(t *testing.T) {
	for _, active := range []bool{false, true} {
		t.Run(fmt.Sprintf("active=%t", active), func(t *testing.T) {
			m := environmentFixture(t)
			m.Environment.Integrated = active
			want := "Shell integration inactive"
			if active {
				want = "Shell integration active"
			}
			if view := ansi.Strip(m.View().Content); !strings.Contains(view, want) {
				t.Fatalf("missing integration state %q: %s", want, view)
			}
			m.Env.Query.SetValue("TOKEN")
			envKey(m, 'e')
			envKey(m, 's', tea.ModCtrl)
			if m.Env.Form != nil {
				t.Fatalf("save failed: %s", m.Env.Form.Error)
			}
			if active {
				if !strings.Contains(m.Env.Status, "applies to your shell on exit") {
					t.Fatal("integrated save did not explain when the shell changes")
				}
			} else if !strings.Contains(m.Env.Status, "cfgm only; run cfgm setup") {
				t.Fatal("unintegrated save implied that the parent shell was changed")
			}
		})
	}
}

func TestEnvironmentMouseDoesNotSelectConfigurations(t *testing.T) {
	m := environmentFixture(t)
	m.AppIndex, m.FileIndex, m.Focus, m.Scroll = 0, 1, 1, 3
	if m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("environment view enabled configuration mouse controls")
	}
	for _, msg := range []tea.Msg{
		tea.MouseClickMsg{X: 2, Y: 4, Button: tea.MouseLeft},
		tea.MouseWheelMsg{X: 40, Y: 5, Button: tea.MouseWheelDown},
		tea.MouseWheelMsg{X: 100, Y: 5, Button: tea.MouseWheelUp},
	} {
		_, cmd := m.Update(msg)
		if cmd != nil || m.AppIndex != 0 || m.FileIndex != 1 || m.Focus != 1 || m.Scroll != 3 {
			t.Fatal("environment mouse input changed hidden configuration state")
		}
	}
	envKey(m, 'k', tea.ModCtrl)
	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("help overlay lost mouse scrolling")
	}
	m.Update(tea.MouseWheelMsg{X: 10, Y: 5, Button: tea.MouseWheelDown})
	if m.HelpScroll != 1 {
		t.Fatal("help overlay did not scroll above environment view")
	}
}
