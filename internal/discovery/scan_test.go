package discovery

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"cfgm/internal/catalog"
	"cfgm/internal/platform"
)

func scanFixture(t *testing.T) (platform.Roots, *catalog.Document, string) {
	t.Helper()
	home := t.TempDir()
	config := filepath.Join(home, ".config")
	os.MkdirAll(config, 0700)
	roots := platform.Roots{Home: home, XDG: config, OS: "linux"}
	doc := &catalog.Document{Discovery: &catalog.DiscoverySettings{Directories: []string{config}, ReplaceDirectories: true}}
	return roots, doc, config
}
func ptr(value bool) *bool { return &value }
func writeConfig(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("value = true\n"), 0600); err != nil {
		t.Fatal(err)
	}
}
func runScan(t *testing.T, doc *catalog.Document, roots platform.Roots) Update {
	t.Helper()
	var final Update
	Scan(context.Background(), doc, roots, func(update Update) { final = update })
	if !final.Progress.Done {
		t.Fatal("scan never completed")
	}
	return final
}
func findApp(apps []Application, id string) *Application {
	for i := range apps {
		if apps[i].ID == id {
			return &apps[i]
		}
	}
	return nil
}
func TestScanFindsUnknownApplicationsAndStandaloneFiles(t *testing.T) {
	roots, doc, config := scanFixture(t)
	writeConfig(t, filepath.Join(config, "unknown-tool", "settings.toml"))
	standalone := filepath.Join(roots.Home, ".neovimconfig")
	writeConfig(t, standalone)
	result := runScan(t, doc, roots)
	app := findApp(result.Apps, "unknown-tool")
	if app == nil || app.Name != "unknown-tool" || len(app.Files) != 1 || !app.Files[0].HasSource(Detected) {
		t.Fatal(result.Apps)
	}
	unnamed := findApp(result.Apps, "")
	if unnamed == nil || unnamed.Name != "Unnamed configurations" || unnamed.Files[0].Path != standalone {
		t.Fatal(result.Apps)
	}
	if app := findApp(result.Apps, "neovim"); app != nil {
		t.Fatal("filename similarity assigned an application", app)
	}
}
func TestNvimUsesIDUnlessNameIsConfigured(t *testing.T) {
	roots, doc, config := scanFixture(t)
	writeConfig(t, filepath.Join(config, "nvim", "init.lua"))
	result := runScan(t, doc, roots)
	app := findApp(result.Apps, "nvim")
	if app == nil || app.Name != "nvim" {
		t.Fatal(result.Apps)
	}
	doc.Entries = []catalog.Entry{{ID: "nvim", Name: "My Editor"}}
	result = runScan(t, doc, roots)
	app = findApp(result.Apps, "nvim")
	if app == nil || app.Name != "My Editor" {
		t.Fatal(result.Apps)
	}
}
func TestScanOverridesCannotBeUndoneByDetection(t *testing.T) {
	roots, doc, config := scanFixture(t)
	original := filepath.Join(config, "nvim", "init.lua")
	other := filepath.Join(config, "nvim", "settings.json")
	custom := filepath.Join(roots.Home, "work.lua")
	for _, p := range []string{original, other, custom} {
		writeConfig(t, p)
	}
	doc.Entries = []catalog.Entry{{ID: "nvim", ReplacePaths: true, Paths: []string{custom}}}
	result := runScan(t, doc, roots)
	app := findApp(result.Apps, "nvim")
	if app == nil || len(app.Files) != 1 || app.Files[0].Path != custom || !app.Files[0].HasSource(Custom) {
		t.Fatal(result.Apps)
	}
	doc.Entries = []catalog.Entry{{ID: "nvim", Enabled: ptr(false)}}
	result = runScan(t, doc, roots)
	if findApp(result.Apps, "nvim") != nil {
		t.Fatal("disabled application reappeared", result.Apps)
	}
}
func TestScanExclusionsLimitsAndOverlappingRoots(t *testing.T) {
	roots, doc, config := scanFixture(t)
	writeConfig(t, filepath.Join(config, "tool", "settings.json"))
	writeConfig(t, filepath.Join(config, "tool", "node_modules", "package.json"))
	writeConfig(t, filepath.Join(config, "tool", "one", "two", "settings.json"))
	writeConfig(t, filepath.Join(config, "tool", "one", "two", "three", "settings.json"))
	doc.Discovery.Directories = append(doc.Discovery.Directories, config)
	result := runScan(t, doc, roots)
	app := findApp(result.Apps, "tool")
	if app == nil || len(app.Files) != 2 || !result.Progress.Done {
		t.Fatal(result)
	}
	if result.Progress.Incomplete() || len(result.Diagnostics) != 0 {
		t.Fatal("scan within the depth boundary should finish without warnings", result)
	}
	limit := 1
	doc.Discovery.MaxEntries = &limit
	result = runScan(t, doc, roots)
	if !result.Progress.EntryLimitReached || len(result.Diagnostics) == 0 {
		t.Fatal("limit was silent", result)
	}
}

func TestScanIncludesHiddenFilesWithoutSettings(t *testing.T) {
	roots, _, config := scanFixture(t)
	roots.ConfigDirectories = []string{config}
	paths := []string{
		filepath.Join(roots.Home, ".neovimconfig"),
		filepath.Join(roots.Home, ".unknown-tool", ".settings.json"),
		filepath.Join(config, "nvim", ".hidden", "settings.toml"),
	}
	for _, path := range paths {
		writeConfig(t, path)
	}
	result := runScan(t, &catalog.Document{}, roots)
	for i, id := range []string{"", "unknown-tool", "nvim"} {
		app := findApp(result.Apps, id)
		if app == nil || len(app.Files) != 1 || app.Files[0].Path != paths[i] {
			t.Fatalf("missing hidden configuration %s: %+v", paths[i], result.Apps)
		}
	}
}
func TestCancelledScanStopsAndReportsIncomplete(t *testing.T) {
	roots, doc, _ := scanFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var final Update
	Scan(ctx, doc, roots, func(update Update) { final = update })
	if !final.Progress.Done || !final.Progress.Cancelled {
		t.Fatal(final)
	}
}

func TestDirectoryIDCanBeConfiguredWithoutInventingAName(t *testing.T) {
	roots, doc, config := scanFixture(t)
	writeConfig(t, filepath.Join(config, "編集器", "settings.toml"))
	result := runScan(t, doc, roots)
	app := findApp(result.Apps, "編集器")
	if app == nil || app.Name != "編集器" {
		t.Fatal(result.Apps)
	}
	doc.Entries = []catalog.Entry{{ID: "編集器", Name: "My editor"}}
	result = runScan(t, doc, roots)
	app = findApp(result.Apps, "編集器")
	if app == nil || app.Name != "My editor" {
		t.Fatal(result.Apps)
	}
}
func TestExplicitCustomPathWinsOwnershipAndIsNotTraversedByExclusion(t *testing.T) {
	roots, doc, config := scanFixture(t)
	p := filepath.Join(config, "nvim", "cache", "settings.json")
	writeConfig(t, p)
	doc.Entries = []catalog.Entry{{ID: "work", Paths: []string{p}}}
	result := runScan(t, doc, roots)
	app := findApp(result.Apps, "work")
	if app == nil || len(app.Files) != 1 || !app.Files[0].HasSource(Custom) {
		t.Fatal(result.Apps)
	}
}
