package discovery

import (
	"cfgm/internal/catalog"
	"cfgm/internal/files"
	"cfgm/internal/platform"
	"fmt"
)

type Source string

const (
	Recognized Source = "Recognized"
	Detected   Source = "Detected"
	Custom     Source = "Custom"
)

type File struct {
	AppID, Path string
	Sources     []Source
	Reason      string
	ReadOnly    bool
}

func (f File) HasSource(source Source) bool {
	for _, value := range f.Sources {
		if value == source {
			return true
		}
	}
	return false
}
func (f File) SourceLabel() string {
	if f.HasSource(Custom) {
		return string(Custom)
	}
	if f.HasSource(Recognized) {
		return string(Recognized)
	}
	return string(Detected)
}

type Application struct {
	ID, Name string
	Files    []File
}

// Discover checks explicit paths for the first responsive list. Scan adds
// convention-based results asynchronously through the same ownership rules.
func Discover(defs []catalog.Definition, roots platform.Roots) ([]Application, []string) {
	var apps []Application
	var diagnostics []string
	for _, def := range defs {
		if def.Disabled {
			continue
		}
		name := def.Name
		if name == "" {
			name = def.ID
		}
		app := Application{ID: def.ID, Name: name}
		seen := map[string]bool{}
		custom := map[string]bool{}
		for _, raw := range def.CustomPaths {
			if p, err := platform.Expand(raw, roots); err == nil {
				custom[platform.PathKey(p)] = true
			}
		}
		for _, candidate := range def.Paths {
			path, err := platform.Expand(candidate, roots)
			if err != nil {
				diagnostics = append(diagnostics, err.Error())
				continue
			}
			key := platform.PathKey(path)
			if seen[key] {
				continue
			}
			seen[key] = true
			access := files.Inspect(path)
			if access.Status == files.Available {
				source := Recognized
				if custom[key] {
					source = Custom
				}
				app.Files = append(app.Files, File{AppID: def.ID, Path: path, Sources: []Source{source}, Reason: "explicitly registered path"})
			} else if access.Status == files.Inaccessible {
				diagnostics = append(diagnostics, fmt.Sprintf("%s: %s (%v)", path, access.Status, access.Err))
			}
		}
		if len(app.Files) > 0 {
			apps = append(apps, app)
		}
	}
	return apps, diagnostics
}
