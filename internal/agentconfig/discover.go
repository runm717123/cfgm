// Package agentconfig finds local agent configuration by filesystem layout.
package agentconfig

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"cfgm/internal/discovery"
	"cfgm/internal/files"
)

type Roots struct {
	Home, Local           string
	ClaudeHome, CodexHome string
}

type Node struct {
	Name, Key string
	File      discovery.File
	Children  []Node
	target    string
}

type Result struct {
	Agents        []Node
	Diagnostics   []string
	PluginTargets map[string]bool
}

type scanner struct {
	ctx           context.Context
	appID         string
	seen          map[string]bool
	packages      map[string]bool
	pluginTargets map[string]bool
	diagnostics   []string
	entriesLeft   int
}

const entryLimit = 50_000

func Discover(ctx context.Context, roots Roots) Result {
	s := scanner{ctx: ctx, pluginTargets: make(map[string]bool)}
	result := Result{}
	for _, agent := range []struct {
		id, name, home string
	}{
		{"claude", "Claude Code", roots.ClaudeHome},
		{"codex", "Codex", roots.CodexHome},
	} {
		node := Node{Name: agent.name, Key: agent.id}
		s.appID = agent.id + "/global"
		if filepath.IsAbs(agent.home) {
			node.add(s.scope(agent.id, "Global", roots.Home, agent.home))
		}
		s.appID = agent.id + "/local"
		if filepath.IsAbs(roots.Local) {
			node.add(s.scope(agent.id, "Local", roots.Local, filepath.Join(roots.Local, "."+agent.id)))
		}
		if len(node.Children) > 0 {
			result.Agents = append(result.Agents, node)
		}
	}
	// A package file may be visible in another scope or through a symlink.
	s.markPluginFiles(result.Agents)
	result.Diagnostics = s.diagnostics
	result.PluginTargets = s.pluginTargets
	return result
}

func (s *scanner) markPluginFiles(nodes []Node) {
	for i := range nodes {
		node := &nodes[i]
		if s.pluginTargets[node.target] {
			node.File.ReadOnly = true
			node.File.Reason = "Plugin file · read-only"
		}
		s.markPluginFiles(node.Children)
	}
}

func (n *Node) add(children ...Node) {
	for _, child := range children {
		if child.File.Path != "" || len(child.Children) > 0 {
			n.Children = append(n.Children, child)
		}
	}
}

func (s *scanner) scope(agent, name, base, dir string) Node {
	s.entriesLeft = entryLimit
	s.seen = make(map[string]bool)
	s.packages = make(map[string]bool)
	scope := Node{Name: name, Key: s.appID}
	skills := Node{Name: "Skills", Key: s.appID + "/skills"}
	instructions := Node{Name: "Instructions", Key: s.appID + "/instructions"}
	settings := Node{Name: "Settings", Key: s.appID + "/settings"}
	plugins := Node{Name: "Plugins", Key: s.appID + "/plugins"}
	// Package entries take precedence over standalone entries for the same path in this scope.
	s.collectPlugins(&plugins, agent, base, dir, name == "Local")
	if agent == "codex" {
		s.addFiles(&instructions, dir, "AGENTS.md", "AGENTS.override.md")
		s.addFiles(&settings, dir, "config.toml")
		if name == "Local" {
			s.addFiles(&instructions, base, "AGENTS.md", "AGENTS.override.md")
		}
		if filepath.IsAbs(base) {
			s.addSkills(&skills, filepath.Join(base, ".agents", "skills"), false)
		}
	} else {
		s.addFiles(&instructions, dir, "CLAUDE.md")
		s.addFiles(&settings, dir, "settings.json")
		if name == "Local" {
			s.addFiles(&instructions, base, "CLAUDE.md", "CLAUDE.local.md")
			s.addFiles(&settings, dir, "settings.local.json")
		}
	}
	s.addSkills(&skills, filepath.Join(dir, "skills"), false)
	scope.add(skills, instructions, settings, plugins)
	return scope
}

func (s *scanner) addFiles(group *Node, dir string, names ...string) {
	for _, name := range names {
		group.add(s.file(filepath.Join(dir, name), name, false))
	}
}

func (s *scanner) addSkills(group *Node, dir string, readOnly bool) {
	for _, skill := range s.directories(dir) {
		name := filepath.Base(skill)
		if readOnly {
			name = "skills/" + name + "/SKILL.md"
		}
		group.add(s.file(filepath.Join(skill, "SKILL.md"), name, readOnly))
	}
}

func (s *scanner) collectPlugins(group *Node, agent, base, dir string, local bool) {
	if local {
		group.add(s.plugin(agent, base, filepath.Base(base), true))
		for _, pkg := range s.directories(filepath.Join(base, "plugins")) {
			group.add(s.plugin(agent, pkg, filepath.Base(pkg), true))
		}
	}
	if agent == "claude" {
		for _, skill := range s.directories(filepath.Join(dir, "skills")) {
			group.add(s.plugin(agent, skill, filepath.Base(skill), true))
		}
	}
	root := filepath.Join(dir, "plugins")
	for _, pkg := range s.directories(root) {
		name := filepath.Base(pkg)
		if name != "cache" && name != "data" && name != "marketplaces" {
			group.add(s.plugin(agent, pkg, name, true))
		}
	}
	for _, source := range s.directories(filepath.Join(root, "cache")) {
		for _, pkg := range s.directories(source) {
			for _, version := range s.directories(pkg) {
				name := fmt.Sprintf("%s (%s/%s)", filepath.Base(pkg), filepath.Base(source), filepath.Base(version))
				group.add(s.plugin(agent, version, name, false))
			}
		}
	}
}

func (s *scanner) plugin(agent, path, name string, requireManifest bool) Node {
	if s.packages[path] || s.ctx.Err() != nil {
		return Node{}
	}
	plugin := Node{Name: name, Key: s.appID + "/plugin/" + path}
	manifests := []string{".claude-plugin/plugin.json"}
	if agent == "codex" {
		manifests = []string{"plugin.json", ".codex-plugin/plugin.json"}
	}
	for _, manifest := range manifests {
		plugin.add(s.file(filepath.Join(path, manifest), manifest, true))
	}
	if len(plugin.Children) == 0 && requireManifest {
		return Node{}
	}
	s.packages[path] = true
	plugin.add(s.file(filepath.Join(path, "README.md"), "README.md", true))
	plugin.add(s.file(filepath.Join(path, "SKILL.md"), "SKILL.md", true))
	s.addSkills(&plugin, filepath.Join(path, "skills"), true)
	return plugin
}

func (s *scanner) file(path, name string, readOnly bool) Node {
	if s.seen[path] || s.ctx.Err() != nil {
		return Node{}
	}
	access := files.Inspect(path)
	if access.Status != files.Available {
		if access.Status == files.Inaccessible {
			s.diagnostics = append(s.diagnostics, fmt.Sprintf("%s: %v", path, access.Err))
		}
		return Node{}
	}
	s.seen[path] = true
	if readOnly {
		s.pluginTargets[access.Target] = true
	}
	return Node{
		Name: name, Key: s.appID + "\x00" + path, target: access.Target,
		File: discovery.File{AppID: s.appID, Path: path, Reason: "Agent configuration"},
	}
}

func (s *scanner) directories(path string) []string {
	if s.ctx.Err() != nil || s.entriesLeft <= 0 {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if !os.IsNotExist(err) {
			s.diagnostics = append(s.diagnostics, err.Error())
		}
		return nil
	}
	if !info.IsDir() {
		return nil
	}
	dir, err := os.Open(path)
	if err != nil {
		if !os.IsNotExist(err) {
			s.diagnostics = append(s.diagnostics, err.Error())
		}
		return nil
	}
	defer dir.Close()
	var dirs []string
	for s.ctx.Err() == nil && s.entriesLeft > 0 {
		entries, err := dir.ReadDir(min(128, s.entriesLeft))
		s.entriesLeft -= len(entries)
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			child := filepath.Join(path, entry.Name())
			if entry.IsDir() {
				dirs = append(dirs, child)
			} else if entry.Type()&os.ModeSymlink != 0 {
				if info, err := os.Stat(child); err == nil && info.IsDir() {
					dirs = append(dirs, child)
				}
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				s.diagnostics = append(s.diagnostics, err.Error())
			}
			break
		}
	}
	if s.entriesLeft == 0 {
		s.diagnostics = append(s.diagnostics, "Agent scan reached the entry limit at "+path)
	}
	slices.Sort(dirs)
	return dirs
}
