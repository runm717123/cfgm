package discovery

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"cfgm/internal/catalog"
	"cfgm/internal/files"
	"cfgm/internal/platform"
)

// Scan at most three directory levels below each root. Standalone files at
// the root have no inferred application and require no recursive traversal.
const maxDirectoryDepth = 3

type Progress struct {
	Directory          string
	Entries, Files     int
	Done               bool
	StartFailed        bool
	Cancelled          bool
	EntryLimitReached  bool
	UnreadableFolders  int
	DirectoryLinkCycle bool
	OmittedDiagnostics int
}

func (p Progress) Incomplete() bool {
	return p.StartFailed || p.Cancelled || p.EntryLimitReached || p.UnreadableFolders > 0 || p.DirectoryLinkCycle
}

type Update struct {
	Apps        []Application
	Diagnostics []string
	Progress    Progress
	Catalog     *catalog.Document
}
type scanRule struct {
	definition  catalog.Definition
	allowed     map[string]bool
	directories []string
}
type scanState struct {
	ctx                context.Context
	roots              platform.Roots
	document           *catalog.Document
	options            catalog.DiscoveryOptions
	rules              map[string]*scanRule
	exact, customExact map[string][]string
	apps               map[string]*Application
	fileIndexes        map[string]map[string]int
	diagnostics        []string
	diagnosticSet      map[string]bool
	progress           Progress
	emit               func(Update)
	lastEmit           time.Time
	visited            map[string]bool
}

// Scan combines explicit registrations and directory discovery. It never writes
// managed files, reads no preview contents, and checks cancellation between I/O.
func Scan(ctx context.Context, document *catalog.Document, roots platform.Roots, emit func(Update)) {
	options, diagnostics := document.DiscoveryOptions(roots)
	s := &scanState{ctx: ctx, roots: roots, document: document, options: options, rules: map[string]*scanRule{}, exact: map[string][]string{}, customExact: map[string][]string{}, apps: map[string]*Application{}, fileIndexes: map[string]map[string]int{}, diagnosticSet: map[string]bool{}, emit: emit, visited: map[string]bool{}}
	for _, message := range append(diagnostics, document.Diagnostics...) {
		s.diagnostic(message)
	}
	if document.Err != nil {
		s.diagnostic(document.Path + ": " + document.Err.Error())
	}
	s.compile(document.Rules(roots))
	for id, rule := range s.rules {
		if rule.definition.Disabled {
			continue
		}
		for _, path := range rule.definition.Paths {
			if ctx.Err() != nil {
				break
			}
			expanded, err := platform.Expand(path, roots)
			if err != nil {
				s.diagnostic(err.Error())
				continue
			}
			source := Recognized
			if slices.Contains(s.customExact[platform.PathKey(expanded)], id) {
				source = Custom
			}
			s.add(expanded, []string{id}, source, "explicitly registered path")
		}
	}
	s.publish()
	directories := append([]string{}, options.Directories...)
	for _, rule := range s.rules {
		if !rule.definition.Disabled && !rule.definition.ReplacePaths {
			directories = append(directories, rule.directories...)
		}
	}
	// More specific roots win grouping when roots overlap (e.g. /etc/xdg and /etc).
	sort.SliceStable(directories, func(i, j int) bool {
		if len(directories[i]) != len(directories[j]) {
			return len(directories[i]) > len(directories[j])
		}
		return directories[i] < directories[j]
	})
	for _, directory := range directories {
		if ctx.Err() != nil {
			break
		}
		count := 0
		s.progress.Directory = directory
		s.walk(directory, directory, 0, "", false, &count, map[string]bool{})
		s.publish()
	}
	if ctx.Err() == nil {
		count := 0
		s.progress.Directory = roots.Home
		s.walk(roots.Home, roots.Home, 0, "", true, &count, map[string]bool{})
	}
	if ctx.Err() != nil {
		s.progress.Cancelled = true
		s.diagnostic("Scan cancelled before all directories were examined")
	}
	s.progress.Directory = ""
	s.progress.Done = true
	s.publish()
}
func (s *scanState) compile(definitions []catalog.Definition) {
	for _, definition := range definitions {
		rule := &scanRule{definition: definition, allowed: map[string]bool{}}
		for _, raw := range definition.Paths {
			if path, err := platform.Expand(raw, s.roots); err == nil {
				rule.allowed[platform.PathKey(path)] = true
			}
		}
		for _, raw := range definition.DefaultPaths {
			if path, err := platform.Expand(raw, s.roots); err == nil {
				s.exact[platform.PathKey(path)] = append(s.exact[platform.PathKey(path)], definition.ID)
			}
		}
		for _, raw := range definition.CustomPaths {
			if path, err := platform.Expand(raw, s.roots); err == nil {
				key := platform.PathKey(path)
				s.customExact[key] = append(s.customExact[key], definition.ID)
			}
		}
		for _, raw := range definition.Directories {
			path, err := platform.Expand(raw, s.roots)
			if err != nil {
				s.diagnostic(err.Error())
			} else {
				rule.directories = append(rule.directories, path)
			}
		}
		s.rules[definition.ID] = rule
	}
}
func within(path, directory string) bool {
	key, root := platform.PathKey(path), platform.PathKey(directory)
	return key == root || strings.HasPrefix(key, strings.TrimRight(root, string(filepath.Separator))+string(filepath.Separator))
}
func (s *scanState) owners(path, inferred string) []string {
	key := platform.PathKey(path)
	if owners := s.customExact[key]; len(owners) > 0 {
		return owners
	}
	if owners := s.exact[key]; len(owners) > 0 {
		return owners
	}
	longest := -1
	var owners []string
	for id, rule := range s.rules {
		for _, directory := range rule.directories {
			if within(path, directory) {
				if len(directory) > longest {
					longest = len(directory)
					owners = []string{id}
				} else if len(directory) == longest {
					owners = append(owners, id)
				}
			}
		}
	}
	if len(owners) > 0 {
		return owners
	}
	return []string{inferred}
}
func (s *scanState) add(path string, owners []string, source Source, reason string) {
	var allowedOwners []string
	for _, id := range owners {
		rule := s.rules[id]
		if rule == nil || (!rule.definition.Disabled && (!rule.definition.ReplacePaths || rule.allowed[platform.PathKey(path)])) {
			allowedOwners = append(allowedOwners, id)
		}
	}
	if len(allowedOwners) == 0 {
		return
	}
	owners = allowedOwners
	access := files.Inspect(path)
	if access.Status != files.Available {
		if access.Status == files.Inaccessible {
			s.diagnostic(fmt.Sprintf("%s: %s (%v)", path, access.Status, access.Err))
		}
		return
	}
	for _, id := range owners {
		key := platform.PathKey(path)
		rule := s.rules[id]
		name := id
		if id == "" {
			name = "Unnamed configurations"
		}
		if rule != nil && rule.definition.Name != "" {
			name = rule.definition.Name
		}
		app := s.apps[id]
		if app == nil {
			app = &Application{ID: id, Name: name}
			s.apps[id] = app
		}

		indexes := s.fileIndexes[id]
		if indexes == nil {
			indexes = map[string]int{}
			s.fileIndexes[id] = indexes
		}
		if index, ok := indexes[key]; ok {
			if !app.Files[index].HasSource(source) {
				app.Files[index].Sources = append(app.Files[index].Sources, source)
			}
			continue
		}
		indexes[key] = len(app.Files)
		app.Files = append(app.Files, File{AppID: id, Path: path, Sources: []Source{source}, Reason: reason})
		s.progress.Files++
	}
}
func (s *scanState) matches(name string) (bool, string) {
	for _, candidate := range s.options.FileNames {
		if platform.PathKey(candidate) == platform.PathKey(name) {
			return true, "matched file name " + candidate
		}
	}
	extension := strings.ToLower(filepath.Ext(name))
	for _, candidate := range s.options.FileExtensions {
		if extension == strings.ToLower(candidate) {
			return true, "matched extension " + candidate
		}
	}
	for _, pattern := range s.options.FilePatterns {
		if matched, _ := filepath.Match(platform.PathKey(pattern), platform.PathKey(name)); matched {
			return true, "matched file pattern " + pattern
		}
	}
	return false, ""
}
func (s *scanState) excluded(path string) bool {
	for _, name := range s.options.ExcludeDirectories {
		if platform.PathKey(filepath.Base(path)) == platform.PathKey(name) {
			return true
		}
	}
	for _, excluded := range s.options.ExcludePaths {
		if within(path, excluded) {
			return true
		}
	}
	return false
}
func (s *scanState) walk(directory, root string, depth int, inferred string, homeOnly bool, count *int, ancestors map[string]bool) {
	if s.ctx.Err() != nil {
		return
	}
	if *count >= s.options.MaxEntries {
		s.reportEntryLimit(root)
		return
	}
	if s.excluded(directory) {
		return
	}
	key := platform.PathKey(directory)
	if s.visited[key] {
		return
	}
	target, err := filepath.EvalSymlinks(directory)
	if err != nil {
		if !os.IsNotExist(err) {
			s.progress.UnreadableFolders++
			s.diagnostic(fmt.Sprintf("%s: %v", directory, err))
		}
		return
	}
	if s.excluded(target) {
		return
	}
	targetKey := platform.PathKey(target)
	if ancestors[targetKey] {
		s.progress.DirectoryLinkCycle = true
		s.diagnostic("Skipped directory link cycle: " + directory)
		return
	}
	file, err := os.Open(directory)
	if err != nil {
		if !os.IsNotExist(err) {
			s.progress.UnreadableFolders++
			s.diagnostic(fmt.Sprintf("%s: %v", directory, err))
		}
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		s.progress.UnreadableFolders++
		s.diagnostic(fmt.Sprintf("%s: %v", directory, err))
		return
	}
	if !stat.IsDir() {
		return
	}
	s.visited[key] = true
	ancestors[targetKey] = true
	defer delete(ancestors, targetKey)
	for {
		if s.ctx.Err() != nil {
			return
		}
		entries, readErr := file.ReadDir(128)
		if readErr != nil && readErr != io.EOF {
			s.progress.UnreadableFolders++
			s.diagnostic(fmt.Sprintf("%s: %v", directory, readErr))
			return
		}
		for _, entry := range entries {
			if s.ctx.Err() != nil {
				return
			}
			if *count >= s.options.MaxEntries {
				s.reportEntryLimit(root)
				return
			}
			*count = *count + 1
			s.progress.Entries++
			name := entry.Name()
			path := filepath.Join(directory, name)
			if homeOnly && !strings.HasPrefix(name, ".") {
				continue
			}
			if s.excluded(path) {
				continue
			}
			isDirectory := entry.IsDir()
			if entry.Type()&os.ModeSymlink != 0 {
				targetInfo, err := os.Stat(path)
				if err != nil {
					continue
				}
				isDirectory = targetInfo.IsDir()
				if isDirectory && !s.options.FollowSymlinks {
					continue
				}
			}
			if isDirectory {
				if depth >= maxDirectoryDepth {
					continue
				}
				owner := inferred
				if depth == 0 {
					owner = name
					if homeOnly {
						owner = strings.TrimPrefix(name, ".")
					}
				}
				if rule := s.rules[owner]; rule == nil || (!rule.definition.Disabled && !rule.definition.ReplacePaths) {
					s.walk(path, root, depth+1, owner, false, count, ancestors)
				}
			} else {
				if matched, reason := s.matches(name); matched {
					s.add(path, s.owners(path, inferred), Detected, reason+" under "+root)
				}
			}
			if time.Since(s.lastEmit) >= 100*time.Millisecond {
				s.publish()
			}
		}
		if readErr == io.EOF {
			return
		}
	}
}

func (s *scanState) reportEntryLimit(root string) {
	s.progress.EntryLimitReached = true
	s.diagnostic(fmt.Sprintf("Scan stopped at %s: max_entries (%d) reached", root, s.options.MaxEntries))
}
func (s *scanState) diagnostic(message string) {
	if s.diagnosticSet[message] {
		return
	}
	if len(s.diagnostics) >= 200 {
		s.progress.OmittedDiagnostics++
		return
	}
	s.diagnosticSet[message] = true
	s.diagnostics = append(s.diagnostics, message)
}
func (s *scanState) publish() {
	var apps []Application
	for _, app := range s.apps {
		copyApp := Application{ID: app.ID, Name: app.Name, Files: append([]File(nil), app.Files...)}
		for i := range copyApp.Files {
			copyApp.Files[i].Sources = append([]Source(nil), copyApp.Files[i].Sources...)
		}
		sort.Slice(copyApp.Files, func(i, j int) bool {
			return platform.PathKey(copyApp.Files[i].Path) < platform.PathKey(copyApp.Files[j].Path)
		})
		apps = append(apps, copyApp)
	}
	sort.Slice(apps, func(i, j int) bool {
		if apps[i].ID == "" {
			return false
		}
		if apps[j].ID == "" {
			return true
		}
		if apps[i].Name != apps[j].Name {
			return apps[i].Name < apps[j].Name
		}
		return apps[i].ID < apps[j].ID
	})
	diagnostics := append([]string(nil), s.diagnostics...)
	if s.progress.OmittedDiagnostics > 0 {
		diagnostics = append(diagnostics, fmt.Sprintf("%d additional diagnostics omitted", s.progress.OmittedDiagnostics))
	}
	s.emit(Update{Apps: apps, Diagnostics: diagnostics, Progress: s.progress, Catalog: s.document})
	s.lastEmit = time.Now()
}
