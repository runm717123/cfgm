package linux

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSystemEnvironmentReadsAssignmentsWithoutExpansion(t *testing.T) {
	text := "# comment\nPLAIN=yes\nSPACES = 'some spaces'\nEMPTY=\nexport QUOTED=\"$HOME $(command) # literal\" # comment\nHASH=plain # comment\n"
	got, err := ParseEnvironment(strings.NewReader(text))
	want := map[string]string{"PLAIN": "yes", "SPACES": "some spaces", "EMPTY": "", "QUOTED": "$HOME $(command) # literal", "HASH": "plain"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("system values = %#v, %v", got, err)
	}
	for _, text := range []string{"BROKEN", "BAD NAME=value", "A='unterminated", `A="value" trailing`} {
		if _, err := ParseEnvironment(strings.NewReader(text)); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
	values, err := SystemEnvironment(filepath.Join(t.TempDir(), "absent"))
	if err != nil || len(values) != 0 {
		t.Fatalf("missing system file = %#v, %v", values, err)
	}
	if _, err := SystemEnvironment(t.TempDir()); err == nil {
		t.Fatal("system directory treated as environment file")
	}
}
