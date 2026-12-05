package tui

import (
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"cfgm/internal/environment"
)

type environmentView struct {
	Scope                environment.Scope
	Focus, Index, Scroll int
	Query                textinput.Model
	Searching            bool
	Form                 *environmentForm
	Deleting             *environment.Variable
	Status               string
}

type environmentForm struct {
	Name     textinput.Model
	Value    textarea.Model
	Scope    environment.Scope
	Focus    int
	Editing  bool
	Original environment.Variable
	Escaped  bool
	Error    string
}

func (m *Model) environmentVariables() []environment.Variable {
	if m.Environment == nil {
		return nil
	}
	return m.Environment.Variables(m.Env.Scope, m.Env.Query.Value())
}

func (m *Model) selectedVariable() (environment.Variable, bool) {
	variables := m.environmentVariables()
	if len(variables) == 0 {
		return environment.Variable{}, false
	}
	m.Env.Index = max(0, min(m.Env.Index, len(variables)-1))
	return variables[m.Env.Index], true
}

func (m *Model) startEnvironmentForm(edit bool) tea.Cmd {
	if m.Environment == nil {
		return nil
	}
	scope := m.Env.Scope
	var selected environment.Variable
	if edit {
		var ok bool
		selected, ok = m.selectedVariable()
		if !ok {
			return nil
		}
		scope = selected.Scope
	}
	if scope == environment.System {
		m.Dialog = "System variables are read-only. Select Session or User to add a variable."
		return nil
	}
	if scope == environment.All {
		scope = environment.Session
	}
	name := textinput.New()
	name.Prompt = ""
	styleInput(&name)
	value := textarea.New()
	value.Prompt = ""
	value.ShowLineNumbers = false
	value.MaxHeight = 0
	value.MaxWidth = 0
	styles := value.Styles()
	base := lipgloss.NewStyle().Foreground(browseText).Background(panelBackground)
	styles.Focused.Base, styles.Blurred.Base = base, base
	styles.Focused.Text, styles.Blurred.Text = base, base
	styles.Focused.CursorLine, styles.Blurred.CursorLine = base, base
	styles.Focused.EndOfBuffer, styles.Blurred.EndOfBuffer = base.Foreground(browseMuted), base.Foreground(browseMuted)
	styles.Cursor.Color = browseAccent
	value.SetStyles(styles)
	f := &environmentForm{Name: name, Value: value, Scope: scope, Editing: edit}
	if edit {
		f.Original = selected
		f.Name.SetValue(selected.Name)
		f.Value.SetValue(selected.Value)
		// Textarea normalizes tabs and control bytes. Fall back to a quoted
		// literal so editing and saving can preserve the original value exactly.
		if f.Value.Value() != selected.Value {
			f.Escaped = true
			f.Value.SetValue(strconv.Quote(selected.Value))
		}
		f.Focus = 1
	}
	m.Env.Form = f
	m.resizeEnvironmentForm()
	return m.focusEnvironmentForm()
}

func (m *Model) resizeEnvironmentForm() {
	m.Env.Query.SetWidth(max(1, m.Width-6))
	if m.Env.Form == nil {
		return
	}
	m.Env.Form.Name.SetWidth(max(1, m.modalWidth()-6))
	m.Env.Form.Value.SetWidth(max(1, m.modalWidth()-6))
	m.Env.Form.Value.SetHeight(max(1, min(6, m.Height-16)))
}

func (m *Model) focusEnvironmentForm() tea.Cmd {
	f := m.Env.Form
	f.Name.Blur()
	f.Value.Blur()
	if f.Focus == 0 {
		return f.Name.Focus()
	}
	if f.Focus == 1 {
		return f.Value.Focus()
	}
	return nil
}

func (m *Model) saveEnvironmentForm() {
	f := m.Env.Form
	value := f.Value.Value()
	if f.Escaped {
		var err error
		value, err = strconv.Unquote(value)
		if err != nil {
			f.Error = "Keep the surrounding quotes and valid Go string escapes: " + err.Error()
			return
		}
	}
	var err error
	if f.Editing {
		err = m.Environment.Edit(f.Original, f.Scope, value)
	} else {
		err = m.Environment.Save(f.Scope, f.Name.Value(), value, false)
	}
	if err != nil {
		f.Error = err.Error()
		return
	}
	m.Env.Status = fmt.Sprintf("Saved %s in %s", f.Name.Value(), f.Scope)
	if f.Scope == environment.Session || (f.Editing && f.Original.Scope != f.Scope) {
		if m.Environment.Integrated {
			m.Env.Status += " · applies to your shell on exit"
		} else {
			m.Env.Status += " · cfgm only; run cfgm setup and restart your shell"
		}
	}
	m.Env.Scope = f.Scope
	m.Env.Query.SetValue("")
	m.Env.Scroll = 0
	for i, variable := range m.environmentVariables() {
		if variable.Name == f.Name.Value() {
			m.Env.Index = i
			break
		}
	}
	m.Env.Form = nil
}

func (m *Model) environmentUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.Env.Form != nil {
		return m.environmentFormUpdate(msg)
	}
	key, isKey := msg.(tea.KeyPressMsg)
	if m.Env.Deleting != nil {
		if !isKey {
			return m, nil
		}
		switch key.String() {
		case "esc", "n", "q":
			m.Env.Deleting = nil
		case "y":
			variable := *m.Env.Deleting
			if err := m.Environment.Delete(variable.Scope, variable.Name); err != nil {
				m.Dialog = err.Error()
			} else {
				m.Env.Status = "Deleted " + variable.Name + " from " + variable.Scope.String()
				m.Env.Scroll = 0
			}
			m.Env.Deleting = nil
		}
		return m, nil
	}
	if m.Environment == nil {
		if isKey && key.String() == "q" {
			m.Close()
			return m, tea.Quit
		}
		return m, nil
	}
	if m.Env.Searching {
		if isKey {
			switch key.String() {
			case "esc":
				m.Env.Query.SetValue("")
				m.Env.Searching = false
				m.Env.Query.Blur()
				return m, nil
			case "enter":
				m.Env.Searching = false
				m.Env.Query.Blur()
				m.Env.Focus = 1
				return m, nil
			}
		}
		var cmd tea.Cmd
		m.Env.Query, cmd = m.Env.Query.Update(msg)
		m.Env.Index, m.Env.Scroll = 0, 0
		return m, cmd
	}
	if !isKey {
		return m, nil
	}
	switch key.String() {
	case "q":
		m.Close()
		return m, tea.Quit
	case "1", "2", "3":
		m.Env.Focus = int(key.Code - '1')
	case "tab", "l":
		m.Env.Focus = (m.Env.Focus + 1) % 3
	case "shift+tab", "h":
		m.Env.Focus = (m.Env.Focus + 2) % 3
	case "j", "down", "k", "up", "pgdown", "pgup":
		delta := 1
		if key.String() == "k" || key.String() == "up" || key.String() == "pgup" {
			delta = -1
		}
		if m.Env.Focus == 0 {
			m.Env.Scope = environment.Scope((int(m.Env.Scope) + delta + 4) % 4)
			m.Env.Index, m.Env.Scroll = 0, 0
		} else if m.Env.Focus == 1 {
			n := len(m.environmentVariables())
			if n > 0 {
				m.Env.Index = (m.Env.Index + delta + n) % n
				m.Env.Scroll = 0
			}
		} else {
			if key.String() == "pgdown" || key.String() == "pgup" {
				delta *= max(1, m.Height-10)
			}
			rows := m.environmentDetails(m.environmentWidths()[2] - 4)
			m.Env.Scroll = max(0, min(m.Env.Scroll+delta, len(rows)-1))
		}
	case "/":
		m.Env.Query = textinput.New()
		m.Env.Query.Prompt = "/ "
		m.Env.Query.SetWidth(max(1, m.Width-6))
		styleInput(&m.Env.Query)
		m.Env.Searching = true
		m.Env.Index, m.Env.Scroll = 0, 0
		return m, m.Env.Query.Focus()
	case "esc":
		m.Env.Query.SetValue("")
		m.Env.Index, m.Env.Scroll = 0, 0
	case "a":
		return m, m.startEnvironmentForm(false)
	case "e":
		return m, m.startEnvironmentForm(true)
	case "d":
		if variable, ok := m.selectedVariable(); ok {
			if variable.Scope == environment.System {
				m.Dialog = "System variables are read-only."
			} else {
				m.Env.Deleting = &variable
			}
		}
	case "c":
		if variable, ok := m.selectedVariable(); ok {
			m.Env.Status = "Copy requested (terminal clipboard support required)"
			return m, tea.SetClipboard(variable.Value)
		}
	case "r":
		m.Environment.Reload()
		if m.LoadSystemEnvironment != nil {
			m.Environment.SystemValues, m.Environment.SystemError = m.LoadSystemEnvironment()
		}
		m.Env.Status = "Reloaded stored variables; session edits retained"
		m.Env.Index, m.Env.Scroll = 0, 0
	}
	return m, nil
}

func (m *Model) environmentFormUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	f := m.Env.Form
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.Env.Form = nil
			return m, nil
		case "ctrl+s":
			m.saveEnvironmentForm()
			return m, nil
		case "enter":
			if f.Focus != 1 {
				m.saveEnvironmentForm()
				return m, nil
			}
		case "tab", "shift+tab":
			delta := 1
			if key.String() == "shift+tab" {
				delta = 2
			}
			f.Focus = (f.Focus + delta) % 3
			if f.Editing && f.Focus == 0 {
				if delta == 1 {
					f.Focus = 1
				} else {
					f.Focus = 2
				}
			}
			return m, m.focusEnvironmentForm()
		case "left", "right", "space", "up", "down":
			if f.Focus == 2 {
				f.Scope = environment.Scope(1 - int(f.Scope))
				return m, nil
			}
		}
	}
	var cmd tea.Cmd
	if f.Focus == 0 {
		f.Name, cmd = f.Name.Update(msg)
	} else if f.Focus == 1 {
		f.Value, cmd = f.Value.Update(msg)
	}
	return m, cmd
}
