// Package environment manages inherited session values and cfgm-owned user values.
package environment

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

type Scope int

const (
	Session Scope = iota
	User
	System
	All
)

func (s Scope) String() string {
	return [...]string{"Session", "User", "System", "All variables"}[s]
}

type Variable struct {
	Name, Value string
	Scope       Scope
}

func Validate(name, value string) error {
	if name == "" {
		return fmt.Errorf("variable name is required")
	}
	for i, c := range name {
		if c != '_' && (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && (i == 0 || c < '0' || c > '9') {
			return fmt.Errorf("use letters, digits, and underscores; start with a letter or underscore")
		}
	}
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("values cannot contain NUL bytes")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("values must be valid UTF-8")
	}
	return nil
}

type Manager struct {
	Store        *Store
	SystemValues map[string]string
	SystemError  error
	UserError    error
	Integrated   bool
	session      map[string]string
	changes      map[string]*string
}

func New(path string, inherited []string) *Manager {
	m := &Manager{Store: &Store{Path: path}, session: map[string]string{}, changes: map[string]*string{}}
	for _, entry := range inherited {
		if name, value, ok := strings.Cut(entry, "="); ok {
			m.session[name] = value
		}
	}
	m.Reload()
	return m
}

func (m *Manager) Reload() { m.UserError = m.Store.Load() }

func (m *Manager) Variables(scope Scope, query string) []Variable {
	var result []Variable
	query = strings.ToLower(query)
	sources := []struct {
		scope  Scope
		values map[string]string
	}{
		{scope: Session, values: m.session},
		{scope: User, values: m.Store.Values},
		{scope: System, values: m.SystemValues},
	}
	for _, source := range sources {
		if scope != All && source.scope != scope {
			continue
		}
		for name, value := range source.values {
			if strings.Contains(strings.ToLower(name), query) {
				result = append(result, Variable{Name: name, Value: value, Scope: source.scope})
			}
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name == result[j].Name {
			return result[i].Scope < result[j].Scope
		}
		return result[i].Name < result[j].Name
	})
	return result
}

func (m *Manager) Get(scope Scope, name string) (string, bool) {
	var values map[string]string
	switch scope {
	case Session:
		values = m.session
	case User:
		values = m.Store.Values
	case System:
		values = m.SystemValues
	}
	value, ok := values[name]
	return value, ok
}

// Save keeps an edit's scope and name stable. Add uses replace=false to catch duplicates.
func (m *Manager) Save(scope Scope, name, value string, replace bool) error {
	if scope != Session && scope != User {
		return fmt.Errorf("System variables are read-only; select Session or User")
	}
	if err := Validate(name, value); err != nil {
		return err
	}
	if _, exists := m.Get(scope, name); exists && !replace {
		return fmt.Errorf("%s already exists in %s; use Edit", name, scope)
	}
	if scope == User {
		return m.saveUser(name, &value)
	}
	m.session[name] = value
	m.changes[name] = &value
	return nil
}

// Edit changes a value and optionally its lifetime. Both scope conversions keep
// the value active in Session; User -> Session also removes the persistent entry.
// Commit persistent changes first so a failed write leaves the session intact.
func (m *Manager) Edit(original Variable, scope Scope, value string) error {
	if (original.Scope != Session && original.Scope != User) || (scope != Session && scope != User) {
		return fmt.Errorf("System variables are read-only; select Session or User")
	}
	if err := Validate(original.Name, value); err != nil {
		return err
	}
	current, exists := m.Get(original.Scope, original.Name)
	if !exists || current != original.Value {
		return fmt.Errorf("%s changed since editing began; cancel and reload before editing again", original.Name)
	}
	if scope == original.Scope {
		return m.Save(scope, original.Name, value, true)
	}
	if destination, exists := m.Get(scope, original.Name); exists && destination != original.Value && destination != value {
		return fmt.Errorf("%s already has a different value in %s; edit that entry or remove it before changing scope", original.Name, scope)
	}
	var err error
	if scope == User {
		err = m.saveUser(original.Name, &value)
	} else {
		err = m.saveUser(original.Name, nil)
	}
	if err != nil {
		return err
	}
	m.session[original.Name] = value
	m.changes[original.Name] = &value
	return nil
}

func (m *Manager) Delete(scope Scope, name string) error {
	if scope != Session && scope != User {
		return fmt.Errorf("System variables are read-only")
	}
	if err := Validate(name, ""); err != nil {
		return err
	}
	if _, ok := m.Get(scope, name); !ok {
		return fmt.Errorf("%s no longer exists; reload variables", name)
	}
	if scope == User {
		return m.saveUser(name, nil)
	}
	delete(m.session, name)
	m.changes[name] = nil
	return nil
}

func (m *Manager) saveUser(name string, value *string) error {
	if m.UserError != nil {
		return fmt.Errorf("reload or repair %s before saving: %w", m.Store.Path, m.UserError)
	}
	values := make(map[string]string, len(m.Store.Values)+1)
	for k, v := range m.Store.Values {
		values[k] = v
	}
	if value == nil {
		delete(values, name)
	} else {
		values[name] = *value
	}
	return m.Store.Save(values)
}

// Environ includes session edits for editor subprocesses without mutating cfgm's
// startup environment (which also determines discovery paths and settings).
func (m *Manager) Environ() []string {
	var result []string
	for name, value := range m.session {
		result = append(result, name+"="+value)
	}
	sort.Strings(result)
	return result
}

// SessionOverride distinguishes edits (including deletion) from the inherited
// snapshot, allowing callers to retain their configured environment lookup.
func (m *Manager) SessionOverride(name string) (string, bool) {
	value, changed := m.changes[name]
	if value == nil {
		return "", changed
	}
	return *value, changed
}

func (m *Manager) SessionScript(shell string) (string, error) {
	return Render(shell, m.changes)
}
