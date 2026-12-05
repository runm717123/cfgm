// Package catalog loads application identities and personal settings.
package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"cfgm/internal/platform"
)

type Document struct {
	Path        string
	Entries     []Entry
	Diagnostics []string
	Err         error
	Missing     bool
	Discovery   *DiscoverySettings
	browse      browseSettings
}

type browseSettings struct {
	KeepAppsExpanded *bool `yaml:"keep_apps_expanded"`
}

func (d *Document) KeepAppsExpanded() bool {
	return d == nil || d.browse.KeepAppsExpanded == nil || *d.browse.KeepAppsExpanded
}

func Load(path string) *Document {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Document{Path: path, Missing: true}
	}
	if err != nil {
		return &Document{Path: path, Err: err}
	}
	return parse(path, raw)
}
func parse(path string, raw []byte) *Document {
	d := &Document{Path: path}
	var node yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	err := dec.Decode(&node)
	if err == io.EOF {
		return d
	}
	if err != nil {
		d.Err = err
		return d
	}
	var extra yaml.Node
	if err = dec.Decode(&extra); err != io.EOF {
		d.Err = fmt.Errorf("catalog must contain exactly one YAML document")
		return d
	}
	if len(node.Content) == 0 {
		return d
	}
	root := node.Content[0]
	if root.Tag == "!!null" && root.Value == "" {
		return d
	}
	if root.Kind != yaml.MappingNode {
		d.Err = fmt.Errorf("catalog root must be a mapping")
		return d
	}
	discoveryNode := nodeField(root, "discovery")
	if discoveryNode != nil {
		settings, err := decodeDiscovery(discoveryNode)
		if err != nil {
			d.Diagnostics = append(d.Diagnostics, "discovery: "+err.Error())
		} else {
			d.Discovery = settings
		}
	}
	if browseNode := nodeField(root, "browse"); browseNode != nil {
		var settings browseSettings
		err := strictTypes(browseNode, reflect.TypeOf(settings))
		if err == nil {
			err = browseNode.Decode(&settings)
		}
		if err != nil {
			d.Diagnostics = append(d.Diagnostics, "browse: "+err.Error())
		} else {
			d.browse = settings
		}
	}
	apps, err := applicationList(root)
	if err != nil {
		d.Err = err
		return d
	}
	counts := map[string]int{}
	for _, record := range apps.Content {
		counts[field(record, "id")]++
	}
	for i, record := range apps.Content {
		var entry Entry
		err := record.Decode(&entry)
		if err == nil {
			err = validateTypes(record)
		}
		if record.Kind != yaml.MappingNode {
			err = fmt.Errorf("entry must be a mapping")
		}
		if err == nil {
			err = Validate(entry)
		}
		if err == nil && counts[entry.ID] > 1 {
			err = fmt.Errorf("duplicate ID %q", entry.ID)
		}
		if err != nil {
			d.Diagnostics = append(d.Diagnostics, fmt.Sprintf("applications[%d] (line %d): %v", i, record.Line, err))
			continue
		}

		d.Entries = append(d.Entries, entry)
	}
	return d
}
func applicationList(root *yaml.Node) (*yaml.Node, error) {
	seen := map[string]bool{}
	var apps *yaml.Node
	for i := 0; i < len(root.Content); i += 2 {
		key := root.Content[i].Value
		if seen[key] {
			return nil, fmt.Errorf("duplicate root key %q", key)
		}
		seen[key] = true
		if key == "applications" {
			apps = root.Content[i+1]
		}
	}
	if apps == nil && (nodeField(root, "discovery") != nil || nodeField(root, "browse") != nil) {
		return &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}, nil
	}
	if apps == nil || apps.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("catalog requires applications, discovery, or browse")
	}
	return apps, nil
}
func field(n *yaml.Node, key string) string {
	if value := nodeField(n, key); value != nil {
		return value.Value
	}
	return ""
}

func Validate(e Entry) error {
	if e.ID == "" || strings.TrimSpace(e.ID) != e.ID || strings.ContainsAny(e.ID, "/\\") {
		return fmt.Errorf("ID must be a nonempty directory name without path separators")
	}
	if e.Name != "" && strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("name must be nonblank when provided")
	}
	for _, r := range e.ID {
		if unicode.IsControl(r) {
			return fmt.Errorf("ID cannot contain control characters")
		}
	}
	if len(e.Paths) == 0 && len(e.PlatformPaths) == 0 && e.ReplacePaths && (e.Enabled == nil || *e.Enabled) {
		return fmt.Errorf("replace_paths requires at least one path")
	}
	for _, directory := range e.Directories {
		if err := platform.ValidatePath(directory); err != nil {
			return err
		}
	}
	for os, paths := range e.PlatformDirectories {
		if !validPlatform(os) {
			return fmt.Errorf("unknown platform %q", os)
		}
		for _, p := range paths {
			if err := platform.ValidatePathSyntax(p); err != nil {
				return err
			}
		}
	}
	for os, paths := range e.PlatformPaths {
		if os != "linux" && os != "macos" && os != "windows" {
			return fmt.Errorf("unknown platform %q", os)
		}
		if len(paths) == 0 {
			return fmt.Errorf("platform_paths.%s must be a nonempty list", os)
		}
		for _, path := range paths {
			if err := platform.ValidatePathSyntax(path); err != nil {
				return err
			}
		}
	}
	for _, p := range e.Paths {
		if err := platform.ValidatePath(p); err != nil {
			return err
		}
	}
	return nil
}

// YAML decoding permits scalar coercion; the catalog schema requires strings.
func validateTypes(record *yaml.Node) error {
	if record.Kind != yaml.MappingNode {
		return fmt.Errorf("entry must be a mapping")
	}
	for i := 0; i < len(record.Content); i += 2 {
		key, value := record.Content[i].Value, record.Content[i+1]
		switch key {
		case "id", "name", "paths", "platform_paths", "directories", "platform_directories", "replace_paths", "enabled":
		default:
			return fmt.Errorf("unknown application field %q", key)
		}
		if key == "id" || key == "name" {
			if value.Kind != yaml.ScalarNode || value.Tag != "!!str" {
				return fmt.Errorf("%s must be a string", key)
			}
		}
		if key == "replace_paths" || key == "enabled" {
			if value.Kind != yaml.ScalarNode || value.Tag != "!!bool" {
				return fmt.Errorf("%s must be true or false", key)
			}
		}
		if key == "platform_paths" || key == "platform_directories" {
			if value.Kind != yaml.MappingNode {
				return fmt.Errorf("platform_paths must map platform names to path lists")
			}
			for j := 0; j < len(value.Content); j += 2 {
				paths := value.Content[j+1]
				if paths.Kind != yaml.SequenceNode {
					return fmt.Errorf("platform paths must be a list of strings")
				}
				for _, path := range paths.Content {
					if path.Kind != yaml.ScalarNode || path.Tag != "!!str" {
						return fmt.Errorf("each platform path must be a string")
					}
				}
			}
		}
		if key == "paths" || key == "directories" {
			if value.Kind != yaml.SequenceNode {
				return fmt.Errorf("paths must be a list of strings")
			}
			for _, path := range value.Content {
				if path.Kind != yaml.ScalarNode || path.Tag != "!!str" {
					return fmt.Errorf("each path must be a string")
				}
			}
		}
	}
	return nil
}

func nodeField(n *yaml.Node, key string) *yaml.Node {
	if n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}
