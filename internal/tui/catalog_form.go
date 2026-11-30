package tui

import (
	"fmt"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"cfgm/internal/catalog"
)

type CatalogForm struct {
	Fields   []textinput.Model
	Focus    int
	OldID    string
	Original catalog.Entry
}

func newForm(entry *catalog.Entry) *CatalogForm {
	f := &CatalogForm{}
	values := []string{"", "", ""}
	if entry != nil {
		f.OldID = entry.ID
		f.Original = *entry
		values = append([]string{entry.ID, entry.Name}, entry.Paths...)
		if len(values) == 2 {
			values = append(values, "")
		}
	}
	for _, value := range values {
		input := textinput.New()
		styleInput(&input)
		input.SetWidth(60)
		input.SetValue(value)
		f.Fields = append(f.Fields, input)
	}
	f.Fields[0].Focus()
	return f
}
func (f *CatalogForm) entry() catalog.Entry {
	e := f.Original
	e.ID = f.Fields[0].Value()
	e.Name = f.Fields[1].Value()
	e.Paths = nil
	for _, input := range f.Fields[2:] {
		if value := input.Value(); value != "" {
			e.Paths = append(e.Paths, value)
		}
	}
	return e
}
func (m *Model) formUpdate(msg tea.Msg) (tea.Model, tea.Cmd) {
	f := m.Form
	for i := range f.Fields {
		f.Fields[i].SetWidth(min(60, max(6, m.Width-12)))
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			m.Form = nil
			return m, nil
		case "ctrl+s":
			e := f.entry()
			if len(e.Paths) == 0 && len(e.PlatformPaths) == 0 && len(e.Directories) == 0 && len(e.PlatformDirectories) == 0 && len(f.Original.Paths) > 0 && f.OldID != "" && (e.Enabled == nil || *e.Enabled) {
				m.Dialog = "Remove the final path and catalog registration " + f.OldID + "?\ny confirm · Esc/q cancel"
				m.confirm = func() tea.Cmd { return m.saveEntry(f.OldID, nil) }
				return m, nil
			}
			if err := catalog.Validate(e); err != nil {
				m.Dialog = err.Error()
				return m, nil
			}
			for _, old := range m.Catalog.Entries {
				if old.ID == f.OldID {
					for _, path := range old.Paths {
						if !contains(e.Paths, path) {
							m.Dialog = "Remove saved path " + path + " from " + old.ID + "?\nSave these changes? y confirm · Esc/q cancel"
							m.confirm = func() tea.Cmd { return m.saveEntry(f.OldID, &e) }
							return m, nil
						}
					}
				}
			}
			return m, m.saveEntry(f.OldID, &e)
		case "ctrl+r":
			f.Original.ReplacePaths = !f.Original.ReplacePaths
			return m, nil
		case "ctrl+d":
			enabled := false
			if f.Original.Enabled != nil && !*f.Original.Enabled {
				enabled = true
			}
			f.Original.Enabled = &enabled
			return m, nil
		case "ctrl+b":
			ids := append(catalog.BuiltinIDs(), "")
			next := 0
			for i, id := range ids {
				if id == f.Fields[0].Value() {
					next = (i + 1) % len(ids)
					break
				}
			}
			f.Fields[0].SetValue(ids[next])
			f.Fields[1].SetValue("")
			return m, nil
		case "ctrl+n":
			input := textinput.New()
			styleInput(&input)
			input.SetWidth(60)
			f.Fields = append(f.Fields, input)
			f.Fields[f.Focus].Blur()
			f.Focus = len(f.Fields) - 1
			return m, f.Fields[f.Focus].Focus()
		case "tab", "enter", "shift+tab":
			f.Fields[f.Focus].Blur()
			delta := 1
			if key.String() == "shift+tab" {
				delta = -1
			}
			f.Focus = (f.Focus + delta + len(f.Fields)) % len(f.Fields)
			return m, f.Fields[f.Focus].Focus()
		}
	}
	var cmd tea.Cmd
	f.Fields[f.Focus], cmd = f.Fields[f.Focus].Update(msg)
	return m, cmd
}
func contains(paths []string, path string) bool {
	for _, p := range paths {
		if p == path {
			return true
		}
	}
	return false
}
func (f *CatalogForm) view(width, height int) string {
	inner := width - 8
	enabled := f.Original.Enabled == nil || *f.Original.Enabled
	status := fmt.Sprintf("replace_paths: %t · enabled: %t", f.Original.ReplacePaths, enabled)
	rows := []string{}
	hints := []string{}
	if height >= 16 {
		rows = append(rows, muted("Ctrl+B built-in/custom"), muted(status), "")
		hints = []string{"", muted("Tab field · Ctrl+N add path"), muted("Ctrl+R replace · Ctrl+D enable")}
	}
	var fields []string
	for i, input := range f.Fields {
		label := "ID"
		if i == 1 {
			label = "Name"
		}
		if i > 1 {
			label = fmt.Sprintf("Path %d", i-1)
		}
		input.SetWidth(max(1, inner-len(label)-5))
		label += ": "
		if i == f.Focus {
			label = accent(label)
		} else {
			label = muted(label)
		}
		fields = append(fields, label+input.View())
	}
	rows = append(rows, visibleLines(fields, f.Focus, height-8-len(rows)-len(hints))...)
	rows = append(rows, hints...)
	title := "Add catalog registration"
	if f.OldID != "" {
		title = "Edit catalog registration"
	}
	card := framedView(title, rows, "Ctrl+S save · Esc cancel · Ctrl+K help", width-2, height-2)
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, card,
		lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Background(browseBackground)))
}
