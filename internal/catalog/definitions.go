package catalog

import (
	"fmt"

	"go.yaml.in/yaml/v3"

	defaults "cfgm"
	"cfgm/internal/platform"
)

type Definition struct {
	ID, Name                  string
	Paths                     []string
	Directories               []string
	DefaultPaths, CustomPaths []string
	Disabled, ReplacePaths    bool
}
type Entry struct {
	ID                  string              `yaml:"id"`
	Name                string              `yaml:"name,omitempty"`
	Paths               []string            `yaml:"paths,omitempty"`
	PlatformPaths       map[string][]string `yaml:"platform_paths,omitempty"`
	Directories         []string            `yaml:"directories,omitempty"`
	PlatformDirectories map[string][]string `yaml:"platform_directories,omitempty"`
	ReplacePaths        bool                `yaml:"replace_paths,omitempty"`
	Enabled             *bool               `yaml:"enabled,omitempty"`
}

var builtinEntries = readBuiltinEntries()

func readBuiltinEntries() []Entry {
	var document struct {
		Applications []Entry `yaml:"applications"`
	}
	if err := yaml.Unmarshal([]byte(defaults.DefaultConfig), &document); err != nil {
		panic(fmt.Sprintf("invalid embedded config.yml: %v", err))
	}
	seen := map[string]bool{}
	for _, entry := range document.Applications {
		if entry.ID == "" || seen[entry.ID] {
			panic("embedded config.yml requires unique nonempty IDs")
		}
		seen[entry.ID] = true
	}
	return document.Applications
}
func BuiltinName(id string) string {
	for _, entry := range builtinEntries {
		if entry.ID == id {
			if entry.Name != "" {
				return entry.Name
			}
			return entry.ID
		}
	}
	return ""
}
func BuiltinIDs() []string {
	var ids []string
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
func entryDirectories(entry Entry, roots platform.Roots) []string {
	if paths, ok := entry.PlatformDirectories[roots.OS]; ok {
		return paths
	}
	return entry.Directories
}
func (d *Document) Definitions(roots platform.Roots) []Definition {
	return mergedDefinitions(builtinEntries, d.Entries, roots)
}
func (d *Document) Rules(roots platform.Roots) []Definition {
	return mergeRules(builtinEntries, d.Entries, roots)
}
func mergedDefinitions(base, overrides []Entry, roots platform.Roots) []Definition {
	var result []Definition
	for _, definition := range mergeRules(base, overrides, roots) {
		if !definition.Disabled {
			result = append(result, definition)
		}
	}
	return result
}
func mergeRules(base, overrides []Entry, roots platform.Roots) []Definition {
	var definitions []Definition
	for _, entry := range base {
		definition := Definition{ID: entry.ID, Name: entry.Name, Disabled: entry.Enabled != nil && !*entry.Enabled}
		if definition.Name == "" {
			definition.Name = definition.ID
		}
		for _, path := range entryPaths(entry, roots) {
			expanded, err := platform.Expand(path, roots)
			if err != nil {
				continue
			}
			definition.Paths = append(definition.Paths, expanded)
			definition.DefaultPaths = append(definition.DefaultPaths, expanded)
		}
		for _, directory := range entryDirectories(entry, roots) {
			expanded, err := platform.Expand(directory, roots)
			if err == nil {
				definition.Directories = append(definition.Directories, expanded)
			}
		}
		definitions = append(definitions, definition)
	}
	for _, entry := range overrides {
		index := -1
		for i := range definitions {
			if definitions[i].ID == entry.ID {
				index = i
				break
			}
		}
		if index < 0 {
			definitions = append(definitions, Definition{ID: entry.ID, Name: entry.ID})
			index = len(definitions) - 1
		}
		definition := &definitions[index]
		if entry.Name != "" {
			definition.Name = entry.Name
		}
		if entry.Enabled != nil {
			definition.Disabled = !*entry.Enabled
		}
		paths := entryPaths(entry, roots)
		applicable := len(paths) > 0 || len(entry.PlatformPaths) == 0
		if applicable {
			definition.ReplacePaths = entry.ReplacePaths
			if entry.ReplacePaths {
				definition.Paths = append([]string(nil), paths...)
			} else {
				definition.Paths = append(definition.Paths, paths...)
			}
			definition.CustomPaths = append(definition.CustomPaths, paths...)
		}
		definition.Directories = append(definition.Directories, entryDirectories(entry, roots)...)
	}
	return definitions
}
