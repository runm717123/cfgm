package environment

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSessionChangesStayLocalAndRenderForShell(t *testing.T) {
	m := New(filepath.Join(t.TempDir(), "environment.json"), []string{"CFGM_VALUE=before", "CFGM_DELETE=remove", "CFGM_EMPTY=", "CFGM_EQUALS=a=b"})
	if err := m.Save(Session, "CFGM_VALUE", "after\nwith 'quotes'", true); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(Session, "CFGM_DELETE"); err != nil {
		t.Fatal(err)
	}
	if err := m.Save(Session, "CFGM_NEW", "", false); err != nil {
		t.Fatal(err)
	}
	want := []string{"CFGM_EMPTY=", "CFGM_EQUALS=a=b", "CFGM_NEW=", "CFGM_VALUE=after\nwith 'quotes'"}
	if got := m.Environ(); !reflect.DeepEqual(got, want) {
		t.Fatalf("child environment = %#v", got)
	}
	script, err := m.SessionScript("bash")
	if err != nil || !strings.Contains(script, "unset CFGM_DELETE") || strings.Contains(script, "CFGM_EQUALS") {
		t.Fatalf("session script = %q, %v", script, err)
	}
	if _, err := os.Stat(m.Store.Path); !os.IsNotExist(err) {
		t.Fatalf("session edits wrote persistent storage: %v", err)
	}
}

func TestPersistentUserValuesReloadWithoutChangingSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings", "environment.json")
	m := New(path, []string{"EDITOR=original"})
	value := "Unicode 配置\nquotes ' and \" and $() and \\"
	if err := m.Save(User, "EDITOR", value, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Get(Session, "EDITOR"); got != "original" {
		t.Fatalf("persistent edit changed session to %q", got)
	}
	reopened := New(path, nil)
	if reopened.UserError != nil {
		t.Fatal(reopened.UserError)
	}
	if got, ok := reopened.Get(User, "EDITOR"); !ok || got != value {
		t.Fatalf("reopened value = %q, %v", got, ok)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatalf("store mode = %v", info.Mode())
	}
	if err := reopened.Delete(User, "EDITOR"); err != nil {
		t.Fatal(err)
	}
	m.Reload()
	if _, ok := m.Get(User, "EDITOR"); ok {
		t.Fatal("deleted variable survived reload")
	}
}

func TestScopesSearchAndValidation(t *testing.T) {
	m := New(filepath.Join(t.TempDir(), "environment.json"), []string{"ZED=z", "SHARED=session", "A=a"})
	m.SystemValues = map[string]string{"SHARED": "system"}
	if err := m.Save(User, "SHARED", "user", false); err != nil {
		t.Fatal(err)
	}
	if got := m.Variables(All, "sHaReD"); !reflect.DeepEqual(got, []Variable{{"SHARED", "session", Session}, {"SHARED", "user", User}, {"SHARED", "system", System}}) {
		t.Fatalf("scope search = %#v", got)
	}
	if got := m.Variables(All, "["); len(got) != 0 {
		t.Fatal("name search interpreted a literal as regex")
	}
	for _, name := range []string{"", "1BAD", "BAD-NAME", "A=B", "A;touch x", "配置"} {
		if err := m.Save(Session, name, "v", false); err == nil {
			t.Errorf("accepted name %q", name)
		}
	}
	for _, value := range []string{"a\x00b", string([]byte{0xff})} {
		if err := m.Save(User, "BAD", value, false); err == nil {
			t.Errorf("accepted value %q", value)
		}
	}
	for _, scope := range []Scope{System, All} {
		if err := m.Save(scope, "SHARED", "changed", true); err == nil {
			t.Fatal("wrote a read-only scope")
		}
		if err := m.Delete(scope, "SHARED"); err == nil {
			t.Fatal("deleted from a read-only scope")
		}
	}
	if err := m.Save(Session, "SHARED", "overwrite", false); err == nil {
		t.Fatal("add silently overwrote an existing variable")
	}
	if err := m.Delete(Session, "MISSING"); err == nil {
		t.Fatal("missing delete succeeded")
	}
}

func TestStoreRejectsStaleWritersAndRecoversOnReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "environment.json")
	first, stale := New(path, nil), New(path, nil)
	if err := first.Save(User, "FIRST", "one", false); err != nil {
		t.Fatal(err)
	}
	if err := stale.Save(User, "SECOND", "two", false); err == nil || !strings.Contains(err.Error(), "reload") {
		t.Fatalf("stale save = %v", err)
	}
	if _, ok := stale.Get(User, "SECOND"); ok {
		t.Fatal("failed save changed in-memory state")
	}
	stale.Reload()
	if err := stale.Save(User, "SECOND", "two", false); err != nil {
		t.Fatal(err)
	}
	first.Reload()
	if len(first.Variables(User, "")) != 2 {
		t.Fatal("reload lost another writer's variable")
	}
	if err := os.WriteFile(path, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	first.Reload()
	if first.UserError == nil {
		t.Fatal("malformed store accepted")
	}
	if err := first.Delete(User, "FIRST"); err == nil {
		t.Fatal("overwrote malformed storage")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "{broken" {
		t.Fatal("malformed storage was changed")
	}
}

func TestStoreFailurePathsPreserveFilesAndValues(t *testing.T) {
	for _, content := range []string{"null", "[]", `{"BAD-NAME":"x"}`, `{"X":1}`, `{"X":"\u0000"}`} {
		t.Run(content, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "environment.json")
			os.WriteFile(path, []byte(content), 0600)
			m := New(path, nil)
			if m.UserError == nil || m.Save(User, "A", "a", false) == nil {
				t.Fatal("invalid store allowed a write")
			}
		})
	}
	path := filepath.Join(t.TempDir(), "environment.json")
	m := New(path, nil)
	if err := os.Mkdir(path+".lock", 0700); err != nil {
		t.Fatal(err)
	}
	if err := m.Save(User, "A", "a", false); err == nil {
		t.Fatal("saved while another writer held the lock")
	}
	if _, ok := m.Get(User, "A"); ok {
		t.Fatal("failed write changed values")
	}
	os.Remove(path + ".lock")
	target := filepath.Join(t.TempDir(), "original")
	os.WriteFile(target, []byte(`{"KEEP":"value"}`), 0600)
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	m.Reload()
	if m.UserError == nil || m.Save(User, "A", "a", false) == nil {
		t.Fatal("followed a symbolic link for persistent writes")
	}
	data, _ := os.ReadFile(target)
	if string(data) != `{"KEEP":"value"}` {
		t.Fatal("symlink target changed")
	}
}

func scopeEditFixture(t *testing.T, source Scope, destination *string) (*Manager, Variable) {
	t.Helper()
	m := New(filepath.Join(t.TempDir(), "environment.json"), nil)
	if err := m.Save(source, "SCOPED", "before", false); err != nil {
		t.Fatal(err)
	}
	if destination != nil {
		other := Scope(1 - int(source))
		if err := m.Save(other, "SCOPED", *destination, false); err != nil {
			t.Fatal(err)
		}
	}
	return m, Variable{Name: "SCOPED", Value: "before", Scope: source}
}

func TestEditChangesScopeAndKeepsValueActive(t *testing.T) {
	for _, source := range []Scope{Session, User} {
		for _, destination := range []string{"absent", "before", "edited\nvalue"} {
			t.Run(source.String()+"/destination="+destination, func(t *testing.T) {
				var existing *string
				if destination != "absent" {
					existing = &destination
				}
				m, original := scopeEditFixture(t, source, existing)
				if err := m.Save(User, "UNRELATED", "keep", false); err != nil {
					t.Fatal(err)
				}
				m.SystemValues = map[string]string{"SCOPED": "system value"}
				target := Scope(1 - int(source))
				if err := m.Edit(original, target, "edited\nvalue"); err != nil {
					t.Fatal(err)
				}
				if value, ok := m.Get(Session, "SCOPED"); !ok || value != "edited\nvalue" {
					t.Fatalf("session after conversion = %q, %v", value, ok)
				}
				if value, changed := m.SessionOverride("SCOPED"); !changed || value != "edited\nvalue" {
					t.Fatal("scope change was not queued for the launching shell")
				}
				reopened := New(m.Store.Path, nil)
				value, persistent := reopened.Get(User, "SCOPED")
				if persistent != (target == User) || (persistent && value != "edited\nvalue") {
					t.Fatalf("persistent after conversion = %q, %v", value, persistent)
				}
				if value, _ := reopened.Get(User, "UNRELATED"); value != "keep" {
					t.Fatal("scope change lost another user variable")
				}
				if value, _ := m.Get(System, "SCOPED"); value != "system value" {
					t.Fatal("scope change modified System")
				}
			})
		}
	}
}

func TestEditScopeRejectsConflictsWithoutChangingEitherScope(t *testing.T) {
	for _, source := range []Scope{Session, User} {
		t.Run(source.String(), func(t *testing.T) {
			destination := "different destination value"
			m, original := scopeEditFixture(t, source, &destination)
			beforeSession := m.Environ()
			beforeScript, _ := m.SessionScript("bash")
			beforeFile, _ := os.ReadFile(m.Store.Path)
			err := m.Edit(original, Scope(1-int(source)), "edited")
			if err == nil || !strings.Contains(err.Error(), "different value") {
				t.Fatalf("conflicting edit = %v", err)
			}
			afterFile, _ := os.ReadFile(m.Store.Path)
			afterScript, _ := m.SessionScript("bash")
			if string(beforeFile) != string(afterFile) || !reflect.DeepEqual(beforeSession, m.Environ()) || beforeScript != afterScript {
				t.Fatal("conflict changed persistence or session")
			}
		})
	}
}

func TestEditScopeFailedSaveLeavesSessionAndFileIntact(t *testing.T) {
	for _, source := range []Scope{Session, User} {
		for _, failure := range []string{"stale", "malformed", "locked"} {
			t.Run(source.String()+"/"+failure, func(t *testing.T) {
				m, original := scopeEditFixture(t, source, nil)
				if err := m.Save(User, "KEEP", "original", false); err != nil {
					t.Fatal(err)
				}
				switch failure {
				case "stale":
					os.WriteFile(m.Store.Path, []byte(`{"KEEP":"external","SCOPED":"before"}`), 0600)
				case "malformed":
					os.WriteFile(m.Store.Path, []byte("{broken"), 0600)
					m.Reload()
				case "locked":
					os.Mkdir(m.Store.Path+".lock", 0700)
				}
				beforeSession := m.Environ()
				beforeScript, _ := m.SessionScript("bash")
				beforeFile, _ := os.ReadFile(m.Store.Path)
				if err := m.Edit(original, Scope(1-int(source)), "edited"); err == nil {
					t.Fatal("scope change succeeded despite persistence failure")
				}
				afterFile, _ := os.ReadFile(m.Store.Path)
				afterScript, _ := m.SessionScript("bash")
				if string(beforeFile) != string(afterFile) || !reflect.DeepEqual(beforeSession, m.Environ()) || beforeScript != afterScript {
					t.Fatal("failed scope change modified persistence or session")
				}
			})
		}
	}
}

func TestEditRejectsChangedSourceAndReadOnlyScopes(t *testing.T) {
	m, original := scopeEditFixture(t, Session, nil)
	if err := m.Save(Session, original.Name, "newer", true); err != nil {
		t.Fatal(err)
	}
	if err := m.Edit(original, User, "edited"); err == nil || !strings.Contains(err.Error(), "changed since") {
		t.Fatalf("changed source edit = %v", err)
	}
	for _, scope := range []Scope{System, All} {
		if err := m.Edit(original, scope, "edited"); err == nil {
			t.Fatalf("edited destination scope %s", scope)
		}
		if err := m.Edit(Variable{Name: "SCOPED", Value: "before", Scope: scope}, Session, "edited"); err == nil {
			t.Fatalf("edited source scope %s", scope)
		}
	}
}
