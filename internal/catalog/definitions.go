package catalog

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	defaults "cfgm"
	"cfgm/internal/platform"
)

type Definition struct {
	ID, Name string
	Paths    []string
}

type Entry struct {
	ID            string              `yaml:"id"`
	Name          string              `yaml:"name,omitempty"`
	Paths         []string            `yaml:"paths,omitempty"`
	PlatformPaths map[string][]string `yaml:"platform_paths,omitempty"`
	ReplacePaths  bool                `yaml:"replace_paths,omitempty"`
	Enabled       *bool               `yaml:"enabled,omitempty"`
}

var builtinEntries = readBuiltinEntries()

func readBuiltinEntries() []Entry {
	var document struct {
		Applications []Entry `yaml:"applications"`
	}
	if err := yaml.Unmarshal([]byte(defaults.DefaultConfig), &document); err != nil {
		panic(fmt.Sprintf("invalid embedded config.yml: %v", err))
	}
	if len(document.Applications) == 0 {
		panic("embedded config.yml requires applications")
	}
	seen := map[string]bool{}
	for _, entry := range document.Applications {
		if entry.ID == "" || strings.TrimSpace(entry.Name) == "" || seen[entry.ID] {
			panic("embedded config.yml requires unique IDs and names")
		}
		seen[entry.ID] = true
	}
	return document.Applications
}

func BuiltinName(id string) string {
	for _, entry := range builtinEntries {
		if entry.ID == id {
			return entry.Name
		}
	}
	return ""
}
func BuiltinIDs() []string {
	ids := make([]string, 0, len(builtinEntries))
	for _, entry := range builtinEntries {
		ids = append(ids, entry.ID)
	}
	return ids
}
func entryPaths(entry Entry, roots platform.Roots) []string {
	if paths, ok := entry.PlatformPaths[roots.OS]; ok {
		return paths
	}
	return entry.Paths
}
func Builtins(roots platform.Roots) []Definition {
	return mergedDefinitions(builtinEntries, nil, roots)
}
func (d *Document) Definitions(roots platform.Roots) []Definition {
	return mergedDefinitions(builtinEntries, d.Entries, roots)
}
func mergedDefinitions(baseEntries, overrides []Entry, roots platform.Roots) []Definition {
	var definitions []Definition
	disabled := map[string]bool{}
	for _, entry := range baseEntries {
		disabled[entry.ID] = entry.Enabled != nil && !*entry.Enabled
		var paths []string
		for _, path := range entryPaths(entry, roots) {
			resolved, err := platform.Expand(path, roots)
			if err != nil {
				panic(fmt.Sprintf("invalid embedded path for %s: %v", entry.ID, err))
			}
			paths = append(paths, resolved)
		}
		definitions = append(definitions, Definition{entry.ID, entry.Name, paths})
	}
	for _, entry := range overrides {
		index := -1
		for i := range definitions {
			if definitions[i].ID == entry.ID {
				index = i
				break
			}
		}
		if entry.Enabled != nil {
			disabled[entry.ID] = !*entry.Enabled
		}
		paths := entryPaths(entry, roots)
		if len(paths) == 0 && len(entry.PlatformPaths) > 0 {
			// A platform-only user entry has no path changes on other platforms.
			continue
		}
		if index >= 0 {
			if entry.ReplacePaths {
				definitions[index].Paths = append([]string(nil), paths...)
			} else {
				definitions[index].Paths = append(definitions[index].Paths, paths...)
			}
		} else {
			definitions = append(definitions, Definition{entry.ID, entry.Name, append([]string(nil), paths...)})
		}
	}
	var enabled []Definition
	for _, definition := range definitions {
		if !disabled[definition.ID] {
			enabled = append(enabled, definition)
		}
	}
	return enabled
}
