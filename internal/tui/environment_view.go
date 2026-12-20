package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/environment"
	"cfgm/internal/files"
)

func (m *Model) environmentWidths() [3]int {
	width := max(4, m.Width-2)
	if m.Width < 90 {
		return [3]int{width, width, width}
	}
	available := width - 2
	scopes, names := available*22/100, available*33/100
	return [3]int{scopes, names, available - scopes - names}
}

func (m *Model) viewTabs(width int) string {
	labels := []string{"Configurations", "Environment Variables"}
	hint := "  Ctrl+T view"
	if m.ScanAgents != nil {
		labels = append(labels, "AI Agent Configuration")
		if width < 79 {
			labels = []string{"Configs", "Env Vars", "AI Agents"}
		}
	}
	if width < 56 {
		hint = " ^T"
		if m.ScanAgents == nil {
			labels = []string{"Configs", "Env Vars"}
		} else if width < 37 {
			labels = []string{"Config", "Env", "Agents"}
		}
	}
	var tabs []string
	for i, label := range labels {
		style := lipgloss.NewStyle().Foreground(browseMuted).Background(panelBackground)
		if ViewMode(i) == m.Mode {
			style = style.Foreground(browseAccent).Bold(true).Background(selectionBackground)
		}
		tabs = append(tabs, style.Render(" "+label+" "))
	}
	return clipLines(strings.Join(tabs, " ")+muted(hint), width)
}

func (m *Model) environmentDetails(width int) []string {
	variable, ok := m.selectedVariable()
	if !ok {
		return []string{"Select a variable to view its details"}
	}
	source, lifetime := "Inherited exported environment", "Current cfgm session"
	if _, changed := m.Environment.SessionOverride(variable.Name); variable.Scope == environment.Session && changed {
		source = "Edited in cfgm"
	}
	if variable.Scope == environment.User {
		source = searchPath(m.Environment.Store.Path, m.Home)
		lifetime = "Persistent; loaded by shell integration in new shells"
	} else if variable.Scope == environment.System {
		source, lifetime = "/etc/environment (read-only)", "Persistent; applied by your login environment"
	} else if m.Environment.Integrated {
		lifetime = "Edits applied on exit; until launching shell closes"
	} else {
		lifetime = "Edits affect cfgm children only; run cfgm setup, then restart your shell"
	}
	value := files.Safe(variable.Value)
	if value == "" {
		value = "(empty)"
	}
	text := singleLine(variable.Name) + "\n\nValue\n" + value + "\n\nScope\n" + variable.Scope.String() +
		"\n\nSource\n" + singleLine(source) + "\n\nLifetime\n" + lifetime
	return strings.Split(ansi.Hardwrap(text, max(1, width), true), "\n")
}

func (m *Model) environmentView() string {
	if m.Env.Form != nil {
		return m.environmentFormView()
	}
	if m.Env.Deleting != nil {
		v := m.Env.Deleting
		return m.modalView("Delete environment variable", []string{
			"Delete " + singleLine(v.Name) + " from " + v.Scope.String() + "?", "", "Press y to delete or Esc to cancel.",
		}, "y delete · n/Esc cancel")
	}
	width := max(1, m.Width-2)
	padding := 1
	if m.Height < 12 {
		padding = 0
	}
	height := max(3, m.Height-5-2*padding)
	if m.Width < 90 {
		height = max(3, height-1)
	}
	widths := m.environmentWidths()
	variables := m.environmentVariables()
	m.selectedVariable()
	var scopes, names []string
	for scope := environment.Session; scope <= environment.All; scope++ {
		prefix := "  "
		if scope == m.Env.Scope {
			prefix = "› "
		}
		scopes = append(scopes, browseRow(prefix+scope.String(), widths[0]-4, scope == m.Env.Scope, m.Env.Focus == 0))
	}
	for i, variable := range variables {
		prefix := "  "
		if i == m.Env.Index {
			prefix = "› "
		}
		label := prefix + singleLine(variable.Name)
		if m.Env.Scope == environment.All {
			label = alignEnds(label, variable.Scope.String(), widths[1]-4)
		}
		names = append(names, browseRow(label, widths[1]-4, i == m.Env.Index, m.Env.Focus == 1))
	}
	if len(names) == 0 {
		names = []string{"No variables found", "a Add variable"}
	}
	details := m.environmentDetails(widths[2] - 4)
	start := min(m.Env.Scroll, max(0, len(details)-1))
	panels := []struct {
		title string
		rows  []string
	}{
		{"1 Scopes", visibleLines(scopes, int(m.Env.Scope), height-2)},
		{"2 Variables", visibleLines(names, m.Env.Index, height-2)},
		{"3 Details", details[start:]},
	}
	var rendered []string
	for i, panel := range panels {
		if m.Width >= 90 || i == m.Env.Focus {
			rendered = append(rendered, browsePanel(panel.title, panel.rows, widths[i], height, i == m.Env.Focus))
		}
	}
	integration := "Shell integration inactive · cfgm setup"
	if m.Environment != nil && m.Environment.Integrated {
		integration = "Shell integration active"
	}
	if width < 50 {
		integration = "Shell: off · cfgm setup"
		if m.Environment != nil && m.Environment.Integrated {
			integration = "Shell: active"
		}
	}
	status := m.Env.Status + " · " + integration
	if m.Env.Status == "" {
		status = fmt.Sprintf("%d variables · %s", len(variables), integration)
	}
	if m.Environment != nil {
		if m.Environment.UserError != nil {
			status = "User: " + m.Environment.UserError.Error()
		} else if m.Environment.SystemError != nil {
			status = "System: " + m.Environment.SystemError.Error()
		}
	}
	status = singleLine(status)
	if m.Env.Searching {
		status = m.Env.Query.View()
	} else if m.Env.Query.Value() != "" {
		status = "Filter: " + singleLine(m.Env.Query.Value()) + " · Esc clear · " + status
	}
	footer := "Tab Focus · / Search · a Add · e Edit · d Delete · c Copy · r Reload · q Quit"
	if m.Width < 90 {
		footer = "a add · e edit · d delete · c copy · / search\nTab focus · r reload · Ctrl+K help · q quit"
		if width < 50 {
			footer = "a add · e edit · d delete\nTab focus · / search · q quit"
		}
	}
	if m.Env.Searching {
		footer = "Search names · Enter apply · Esc clear · Ctrl+K help"
		if m.Width < 90 {
			footer = "Search names · Enter apply\nEsc clear · Ctrl+K help · Ctrl+C quit"
		}
	}
	title := accent("Config Manager (cfgm)") + muted("  "+singleLine(m.Version))
	body := clipLines(title, width) + "\n" + m.viewTabs(width) + "\n" + lipgloss.JoinHorizontal(lipgloss.Top, renderedWithGaps(rendered)...) +
		"\n" + clipLines(status, width) + "\n\n" + clipLines(footer, width)
	style := lipgloss.NewStyle().Width(m.Width).MaxWidth(m.Width).Padding(padding, 1).Foreground(browseText).Background(browseBackground)
	return renderWithBaseColors(style, body)
}

func (m *Model) environmentFormView() string {
	f := m.Env.Form
	title := "Add environment variable"
	if f.Editing {
		title = "Edit environment variable"
	}
	scope := "Session (Temporary)   User (Persistent)"
	if f.Scope == environment.Session {
		scope = "● Session (Temporary)   ○ User (Persistent)"
	} else {
		scope = "○ Session (Temporary)   ● User (Persistent)"
	}
	if f.Focus == 2 {
		scope = "> " + scope
	}
	if m.modalWidth()-6 < 45 {
		scope = strings.ReplaceAll(strings.ReplaceAll(scope, " (Temporary)", ""), " (Persistent)", "")
		scope = strings.ReplaceAll(scope, "   ", " ")
	}
	valueLabel := "Value (Enter inserts a newline)"
	if f.Escaped {
		valueLabel = "Value (quoted Go string; keep quotes and escapes)"
	}
	rows := []string{muted("Variable name"), f.Name.View(), "", muted(valueLabel)}
	rows = append(rows, strings.Split(f.Value.View(), "\n")...)
	rows = append(rows, "", muted("Scope (←/→ or Space change)"))
	rows = append(rows, strings.Split(ansi.Hardwrap(scope, max(1, m.modalWidth()-6), true), "\n")...)
	if f.Error != "" {
		rows = append(rows, "", "Error: "+singleLine(f.Error))
	}
	// Small terminals show the active field and validation instead of clipping
	// the focused input out of the modal.
	available := max(1, m.Height-8)
	if len(rows) > available {
		if f.Error != "" {
			rows = append([]string{"Error: " + singleLine(f.Error)}, rows...)
		} else if f.Focus == 1 {
			rows = append([]string{muted("Value")}, strings.Split(f.Value.View(), "\n")...)
		} else if f.Focus == 2 {
			rows = strings.Split(ansi.Hardwrap(scope, max(1, m.modalWidth()-6), true), "\n")
		}
		rows = rows[:min(len(rows), available)]
	}
	return m.modalView(title, rows, "Ctrl+S save · Tab field · Esc cancel")
}
