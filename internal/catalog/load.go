// Package catalog owns application identities and lossless YAML record edits.
package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"cfgm/internal/platform"
)

type Document struct {
	Path        string
	Node        yaml.Node
	Entries     []Entry
	Diagnostics []string
	Err         error
	Raw         []byte
	Missing     bool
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
	d := &Document{Path: path, Raw: raw}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	err := dec.Decode(&d.Node)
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
	if len(d.Node.Content) == 0 {
		return d
	}
	root := d.Node.Content[0]
	if root.Tag == "!!null" && root.Value == "" {
		d.Node = yaml.Node{}
		return d
	}
	if root.Kind != yaml.MappingNode {
		d.Err = fmt.Errorf("catalog root must be a mapping")
		return d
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
		if BuiltinName(entry.ID) != "" {
			entry.Name = ""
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
	if apps == nil || apps.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("catalog requires an applications list")
	}
	return apps, nil
}
func field(n *yaml.Node, key string) string {
	if n.Kind != yaml.MappingNode {
		return ""
	}
	for i := 0; i < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1].Value
		}
	}
	return ""
}

var identifier = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func Validate(e Entry) error {
	if !identifier.MatchString(e.ID) {
		return fmt.Errorf("ID must contain lowercase letters, digits and hyphens")
	}
	if BuiltinName(e.ID) == "" && strings.TrimSpace(e.Name) == "" {
		return fmt.Errorf("custom application requires a name")
	}
	disabled := e.Enabled != nil && !*e.Enabled
	enableOnlyBuiltin := BuiltinName(e.ID) != "" && e.Enabled != nil && !e.ReplacePaths
	if len(e.Paths) == 0 && len(e.PlatformPaths) == 0 && !disabled && !enableOnlyBuiltin {
		return fmt.Errorf("paths must be a nonempty list unless enabled is false")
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
		case "id", "name", "paths", "platform_paths", "replace_paths", "enabled":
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
		if key == "platform_paths" {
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
		if key == "paths" {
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
