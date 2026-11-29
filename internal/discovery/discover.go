package discovery

import (
	"fmt"

	"cfgm/internal/catalog"
	"cfgm/internal/files"
	"cfgm/internal/platform"
)

type File struct {
	AppID, Path, Target string
	Status              files.Status
}
type Application struct {
	ID, Name string
	Files    []File
}

func Discover(defs []catalog.Definition, roots platform.Roots) ([]Application, []string) {
	var apps []Application
	var diagnostics []string
	for _, def := range defs {
		app := Application{ID: def.ID, Name: def.Name}
		seen := map[string]bool{}
		for _, candidate := range def.Paths {
			path, err := platform.Expand(candidate, roots)
			if err != nil {
				diagnostics = append(diagnostics, err.Error())
				continue
			}
			if seen[path] {
				continue
			}
			seen[path] = true
			access := files.Inspect(path)
			if access.Status == files.Available {
				app.Files = append(app.Files, File{def.ID, path, access.Target, access.Status})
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
