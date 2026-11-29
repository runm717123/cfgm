package catalog

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"

	"cfgm/internal/platform"
	"go.yaml.in/yaml/v3"
)

type DiscoverySettings struct {
	Directories                []string            `yaml:"directories,omitempty"`
	PlatformDirectories        map[string][]string `yaml:"platform_directories,omitempty"`
	DirectoryVariables         []string            `yaml:"directory_variables,omitempty"`
	PlatformDirectoryVariables map[string][]string `yaml:"platform_directory_variables,omitempty"`
	ReplaceDirectories         bool                `yaml:"replace_directories,omitempty"`
	FollowSymlinks             *bool               `yaml:"follow_symlinks,omitempty"`
	MaxEntries                 *int                `yaml:"max_entries,omitempty"`
	FileExtensions             []string            `yaml:"file_extensions,omitempty"`
	FileNames                  []string            `yaml:"file_names,omitempty"`
	FilePatterns               []string            `yaml:"file_patterns,omitempty"`
	ReplaceFilters             bool                `yaml:"replace_filters,omitempty"`
	ExcludeDirectories         []string            `yaml:"exclude_directories,omitempty"`
	ExcludePaths               []string            `yaml:"exclude_paths,omitempty"`
	ReplaceExclusions          bool                `yaml:"replace_exclusions,omitempty"`
}

type DiscoveryOptions struct {
	Directories                                                               []string
	FollowSymlinks                                                            bool
	MaxEntries                                                                int
	FileExtensions, FileNames, FilePatterns, ExcludeDirectories, ExcludePaths []string
}

func decodeDiscovery(node *yaml.Node) (*DiscoverySettings, error) {
	var result DiscoverySettings
	if err := strictTypes(node, reflect.TypeOf(result)); err != nil {
		return nil, err
	}
	if err := node.Decode(&result); err != nil {
		return nil, err
	}
	if result.MaxEntries != nil && (*result.MaxEntries < 1 || *result.MaxEntries > 10000000) {
		return nil, fmt.Errorf("max_entries must be between 1 and 10000000")
	}
	for _, paths := range [][]string{result.Directories, result.ExcludePaths} {
		for _, path := range paths {
			if err := platform.ValidatePathSyntax(path); err != nil {
				return nil, err
			}
		}
	}
	for os, paths := range result.PlatformDirectories {
		if !validPlatform(os) {
			return nil, fmt.Errorf("unknown platform %q", os)
		}
		for _, path := range paths {
			if err := platform.ValidatePathSyntax(path); err != nil {
				return nil, err
			}
		}
	}
	for os := range result.PlatformDirectoryVariables {
		if !validPlatform(os) {
			return nil, fmt.Errorf("unknown platform %q", os)
		}
	}
	for _, pattern := range result.FilePatterns {
		if _, err := filepath.Match(pattern, ""); err != nil {
			return nil, fmt.Errorf("file_patterns: %w", err)
		}
	}
	for _, extension := range result.FileExtensions {
		if !strings.HasPrefix(extension, ".") || strings.ContainsAny(extension, "/\\") {
			return nil, fmt.Errorf("invalid file extension %q", extension)
		}
	}
	for _, name := range append(append([]string{}, result.FileNames...), result.ExcludeDirectories...) {
		if name == "" || strings.ContainsAny(name, "/\\") {
			return nil, fmt.Errorf("expected a directory/file name, got %q", name)
		}
	}
	return &result, nil
}
func validPlatform(value string) bool {
	return value == "linux" || value == "windows" || value == "macos"
}

// YAML permits scalar coercions; discovery settings deliberately do not.
func strictTypes(n *yaml.Node, t reflect.Type) error {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Struct:
		if n.Kind != yaml.MappingNode {
			return fmt.Errorf("discovery must be a mapping")
		}
		fields := map[string]reflect.Type{}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			fields[strings.Split(f.Tag.Get("yaml"), ",")[0]] = f.Type
		}
		seen := map[string]bool{}
		for i := 0; i < len(n.Content); i += 2 {
			key := n.Content[i].Value
			ft, ok := fields[key]
			if !ok {
				return fmt.Errorf("unknown discovery field %q", key)
			}
			if seen[key] {
				return fmt.Errorf("duplicate discovery field %q", key)
			}
			seen[key] = true
			if err := strictTypes(n.Content[i+1], ft); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		}
	case reflect.Slice:
		if n.Kind != yaml.SequenceNode {
			return fmt.Errorf("must be a list")
		}
		for _, child := range n.Content {
			if err := strictTypes(child, t.Elem()); err != nil {
				return err
			}
		}
	case reflect.Map:
		if n.Kind != yaml.MappingNode {
			return fmt.Errorf("must be a mapping")
		}
		seen := map[string]bool{}
		for i := 0; i < len(n.Content); i += 2 {
			key := n.Content[i]
			if key.Tag != "!!str" || seen[key.Value] {
				return fmt.Errorf("invalid or duplicate platform key")
			}
			seen[key.Value] = true
			if err := strictTypes(n.Content[i+1], t.Elem()); err != nil {
				return err
			}
		}
	case reflect.String:
		if n.Kind != yaml.ScalarNode || n.Tag != "!!str" {
			return fmt.Errorf("must be a string")
		}
	case reflect.Bool:
		if n.Kind != yaml.ScalarNode || n.Tag != "!!bool" {
			return fmt.Errorf("must be true or false")
		}
	case reflect.Int:
		if n.Kind != yaml.ScalarNode || n.Tag != "!!int" {
			return fmt.Errorf("must be an integer")
		}
	}
	return nil
}

func (d *Document) DiscoveryOptions(roots platform.Roots) (DiscoveryOptions, []string) {
	options := DiscoveryOptions{
		Directories:        append([]string{}, roots.ConfigDirectories...),
		MaxEntries:         50000,
		FollowSymlinks:     true,
		FileExtensions:     []string{".toml", ".yaml", ".yml", ".ini", ".conf", ".json", ".jsonc", ".cfg", ".xml", ".properties", ".plist"},
		FileNames:          []string{"config", "settings", "preferences", "init.lua", "init.vim", "config.fish"},
		FilePatterns:       []string{".*rc", "*.rc", "*config", "*settings", "*preferences"},
		ExcludeDirectories: []string{".git", "node_modules", ".venv", "venv", "cache", "Cache", "Caches", "logs", "Logs"},
	}
	if len(options.Directories) == 0 && roots.XDG != "" {
		options.Directories = []string{roots.XDG}
	}
	var diagnostics []string
	for _, path := range []string{"~/.cache", "~/.local/share", "~/.local/state", "~/.local/bin", "~/.npm", "~/.cargo", "~/.rustup", "~/.nvm", "~/.vscode/extensions"} {
		if expanded, err := platform.Expand(path, roots); err == nil {
			options.ExcludePaths = append(options.ExcludePaths, expanded)
		}
	}
	if settings := d.Discovery; settings != nil {
		if settings.ReplaceDirectories {
			options.Directories = nil
		}
		paths := append([]string{}, settings.Directories...)
		paths = append(paths, settings.PlatformDirectories[roots.OS]...)
		for _, path := range paths {
			expanded, err := platform.Expand(path, roots)
			if err != nil {
				diagnostics = append(diagnostics, "discovery directory: "+err.Error())
			} else {
				options.Directories = append(options.Directories, expanded)
			}
		}
		variables := append([]string{}, settings.DirectoryVariables...)
		variables = append(variables, settings.PlatformDirectoryVariables[roots.OS]...)
		for _, name := range variables {
			values, ok := roots.DirectoryLists[name]
			if !ok {
				diagnostics = append(diagnostics, "unsupported directory-list variable "+name)
				continue
			}
			options.Directories = append(options.Directories, values...)
		}
		if settings.FollowSymlinks != nil {
			options.FollowSymlinks = *settings.FollowSymlinks
		}
		if settings.MaxEntries != nil {
			options.MaxEntries = *settings.MaxEntries
		}
		if settings.ReplaceFilters {
			options.FileExtensions = nil
			options.FileNames = nil
			options.FilePatterns = nil
		}
		options.FileExtensions = append(options.FileExtensions, settings.FileExtensions...)
		options.FileNames = append(options.FileNames, settings.FileNames...)
		options.FilePatterns = append(options.FilePatterns, settings.FilePatterns...)
		if settings.ReplaceExclusions {
			options.ExcludeDirectories = nil
			options.ExcludePaths = nil
		}
		options.ExcludeDirectories = append(options.ExcludeDirectories, settings.ExcludeDirectories...)
		for _, path := range settings.ExcludePaths {
			expanded, err := platform.Expand(path, roots)
			if err != nil {
				diagnostics = append(diagnostics, "discovery exclusion: "+err.Error())
			} else {
				options.ExcludePaths = append(options.ExcludePaths, expanded)
			}
		}
	}
	seen := map[string]bool{}
	var unique []string
	for _, directory := range options.Directories {
		key := platform.PathKey(directory)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, directory)
		}
	}
	options.Directories = unique
	return options, diagnostics
}
