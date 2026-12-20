package agentconfig

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/discovery"
)

func TestDiscoverFilesByAgentAndScope(t *testing.T) {
	dir := t.TempDir()
	roots := Roots{
		Home:       filepath.Join(dir, "home"),
		Local:      filepath.Join(dir, "project", "src"),
		ClaudeHome: filepath.Join(dir, "home", ".claude"),
		CodexHome:  filepath.Join(dir, "codex home"),
	}
	allowed := []struct {
		path, scope string
		readOnly    bool
	}{
		{"home/.claude/CLAUDE.md", "claude/global", false},
		{"home/.claude/settings.json", "claude/global", false},
		{"home/.claude/skills/review/SKILL.md", "claude/global", false},
		{"home/.claude/skills/workflow/.claude-plugin/plugin.json", "claude/global", true},
		{"home/.claude/skills/workflow/SKILL.md", "claude/global", true},
		{"home/.agents/skills/format/SKILL.md", "codex/global", false},
		{"codex home/AGENTS.override.md", "codex/global", false},
		{"codex home/config.toml", "codex/global", false},
		{"codex home/plugins/cache/source/review/v1/.codex-plugin/plugin.json", "codex/global", true},
		{"codex home/plugins/cache/source/review/v1/skills/review/SKILL.md", "codex/global", true},
		{"project/src/CLAUDE.md", "claude/local", false},
		{"project/src/.claude/settings.local.json", "claude/local", false},
		{"project/src/AGENTS.md", "codex/local", false},
		{"project/src/.agents/skills/format/SKILL.md", "codex/local", false},
		{"project/src/.codex/config.toml", "codex/local", false},
		{"project/src/plugins/example/plugin.json", "codex/local", true},
		{"project/src/plugins/example/README.md", "codex/local", true},
	}
	for _, file := range allowed {
		writeFixture(t, filepath.Join(dir, file.path))
	}
	for _, path := range []string{
		"home/.codex/config.toml",
		"codex home/auth.json",
		"codex home/plugins/cache/source/review/v1/data/settings.json",
		"project/AGENTS.md",
		"project/.claude/settings.json",
		"project/src/docs/AGENTS.md",
		"project/src/.agents/skills/format/notes.md",
		"project/src/plugins/no-manifest/README.md",
	} {
		writeFixture(t, filepath.Join(dir, path))
	}

	result := Discover(context.Background(), roots)
	if len(result.Diagnostics) != 0 {
		t.Fatalf("discovery diagnostics: %v", result.Diagnostics)
	}
	got := make(map[fileEntry]discovery.File)
	collectFiles(result.Agents, got)
	if len(got) != len(allowed) {
		t.Errorf("found %d files, want %d: %v", len(got), len(allowed), got)
	}
	for _, want := range allowed {
		path := filepath.Join(dir, want.path)
		file := got[fileEntry{want.scope, path}]
		if file.Path != path || file.AppID != want.scope || file.ReadOnly != want.readOnly {
			t.Errorf("%s: got %+v, want scope %s and read-only %t", want.path, file, want.scope, want.readOnly)
		}
	}
}

func TestDiscoverKeepsFilesInBothMatchingScopes(t *testing.T) {
	home := t.TempDir()
	codexHome := filepath.Join(home, ".codex")
	settings := filepath.Join(codexHome, "config.toml")
	skill := filepath.Join(home, ".agents", "skills", "review", "SKILL.md")
	writeFixture(t, settings)
	writeFixture(t, skill)

	result := Discover(context.Background(), Roots{
		Home: home, Local: home, CodexHome: codexHome,
	})
	got := make(map[fileEntry]discovery.File)
	collectFiles(result.Agents, got)
	for _, scope := range []string{"codex/global", "codex/local"} {
		for _, path := range []string{settings, skill} {
			file, found := got[fileEntry{scope, path}]
			if !found || file.ReadOnly {
				t.Errorf("%s %s: expected an editable entry, got %+v", scope, path, file)
			}
		}
	}
}

func TestDiscoverProtectsPluginFilesAcrossScopesAndSymlinks(t *testing.T) {
	home := t.TempDir()
	packageRoot := filepath.Join(home, "project")
	bundled := filepath.Join(packageRoot, "skills", "review", "SKILL.md")
	writeFixture(t, bundled)
	writeFixture(t, filepath.Join(packageRoot, "plugin.json"))
	alias := filepath.Join(home, ".agents", "skills", "linked-review")
	if err := os.MkdirAll(filepath.Dir(alias), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(bundled), alias); err != nil {
		t.Fatal(err)
	}

	result := Discover(context.Background(), Roots{
		Home: home, Local: packageRoot, CodexHome: packageRoot,
	})
	got := make(map[fileEntry]discovery.File)
	collectFiles(result.Agents, got)
	for _, key := range []fileEntry{
		{"codex/global", bundled},
		{"codex/local", bundled},
		{"codex/global", filepath.Join(alias, "SKILL.md")},
	} {
		file, found := got[key]
		if !found || !file.ReadOnly {
			t.Errorf("%s %s: expected a read-only entry, got %+v", key.scope, key.path, file)
		}
	}
}

type fileEntry struct{ scope, path string }

func collectFiles(nodes []Node, collected map[fileEntry]discovery.File) {
	for _, node := range nodes {
		file := node.File
		if file.Path != "" {
			collected[fileEntry{file.AppID, file.Path}] = file
		}
		collectFiles(node.Children, collected)
	}
}

func writeFixture(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
}
