package tui

import (
	"context"
	"os"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/environment"
	"cfgm/internal/files"
)

type Model struct {
	Environment                *environment.Manager
	LoadSystemEnvironment      func() (map[string]string, error)
	EnvironmentOpen            bool
	Env                        environmentView
	Apps                       []discovery.Application
	Catalog                    *catalog.Document
	Diagnostics                []string
	AppIndex, FileIndex, Focus int
	Width, Height              int
	Version                    string
	Dialog                     string
	DialogScroll               int
	OpeningConfig              bool
	HelpOpen                   bool
	HelpScroll                 int
	Search                     textinput.Model
	Searching                  bool
	SearchMode                 SearchMode
	SearchResults              []SearchResult
	SearchError                string
	SearchBusy                 bool
	SearchGeneration           uint64
	cancelSearch               context.CancelFunc
	cancelPreview              context.CancelFunc
	ResultIndex                int
	Preview                    files.Page
	PageIndex, Scroll          int
	Generation                 uint64
	Selection                  uint64
	Getenv                     func(string) string
	Home                       string
	cancelWatch                context.CancelFunc
	changes                    <-chan struct{}
	Rescan                     func(context.Context, func(discovery.Update))
	cancelScan                 context.CancelFunc
	scanUpdates                <-chan discovery.Update
	ScanGeneration             uint64
	Scanning                   bool
	ScanProgress               discovery.Progress
}

func New(apps []discovery.Application, c *catalog.Document, diagnostics []string) *Model {
	input := textinput.New()
	input.Prompt = "/ "
	input.SetWidth(60)
	styleInput(&input)
	home, _ := os.UserHomeDir()
	return &Model{Apps: apps, Catalog: c, Diagnostics: diagnostics, Width: 100, Height: 30, Search: input, Getenv: os.Getenv, Home: home}
}
func (m *Model) Init() tea.Cmd { return tea.Batch(m.loadPreview(), m.startWatch(), m.startScan()) }
func (m *Model) Selected() discovery.File {
	if len(m.Apps) == 0 {
		return discovery.File{}
	}
	app := m.Apps[m.AppIndex]
	if len(app.Files) == 0 {
		return discovery.File{}
	}
	return app.Files[m.FileIndex]
}
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case searchMsg:
		return m, m.applySearch(msg)
	case scanMsg:
		return m, m.applyScan(msg)
	case configReadyMsg:
		return m, m.configReady(msg)
	case ConfigEditorDoneMsg:
		m.configEditorDone(msg)
		return m, m.startScan()
	case EditorDoneMsg:
		return m, m.editorDone(msg)
	case watchMsg:
		if msg.Selection == m.Selection && !msg.Closed {
			if m.Searching && m.SearchMode == ContentSearch {
				return m, tea.Batch(m.startSearch(true), m.waitChange())
			}
			return m, tea.Batch(m.loadPreview(), m.waitChange())
		}
	case previewMsg:
		if msg.Generation == m.Generation {
			m.Preview = msg.Page
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.Search.SetWidth(max(1, m.searchInnerWidth()-28))
		m.resizeEnvironmentForm()
		if m.Searching {
			var inputCmd tea.Cmd
			m.Search, inputCmd = m.Search.Update(msg)
			return m, tea.Batch(inputCmd, m.loadPreview())
		}
	default:
		return m.routeInput(msg)
	}
	return m, nil
}
func (m *Model) move(delta int) {
	if len(m.Apps) == 0 {
		return
	}
	if m.Focus == 0 {
		m.AppIndex = (m.AppIndex + delta + len(m.Apps)) % len(m.Apps)
		m.FileIndex = 0
	}
	if m.Focus == 1 {
		n := len(m.Apps[m.AppIndex].Files)
		if n > 0 {
			m.FileIndex = (m.FileIndex + delta + n) % n
		}
	}
}
