package tui

import (
	"context"
	"os"
	"strings"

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
	case tea.KeyPressMsg:
		key := msg.String()
		if key == "ctrl+c" || (key == "q" && (m.Width < 28 || m.Height < 10)) {
			m.Close()
			return m, tea.Quit
		}
		if key == "ctrl+k" {
			m.HelpOpen = !m.HelpOpen
			m.HelpScroll = 0
			return m, nil
		}
		if m.HelpOpen {
			return m.helpUpdate(key)
		}
		if m.OpeningConfig {
			return m, nil
		}
		if m.EnvironmentOpen && (m.Env.Form != nil || m.Env.Deleting != nil) {
			return m.environmentUpdate(msg)
		}
		if key == "ctrl+o" {
			m.Dialog = ""
			m.DialogScroll = 0
			return m, m.openConfig()
		}
		if m.Dialog != "" {
			if key == "j" || key == "down" {
				m.DialogScroll = min(m.DialogScroll+1, max(0, len(m.dialogLines())-m.modalPageHeight()))
				return m, nil
			}
			if key == "k" || key == "up" {
				m.DialogScroll = max(0, m.DialogScroll-1)
				return m, nil
			}
			if key == "esc" || key == "q" || key == "enter" {
				m.Dialog = ""
				m.DialogScroll = 0
			}
			return m, nil
		}
		if m.Searching {
			return m.searchUpdate(msg)
		}
		if key == "ctrl+t" {
			m.EnvironmentOpen = !m.EnvironmentOpen
			if m.EnvironmentOpen && m.Environment == nil {
				m.Dialog = "Environment variable management is available on Linux AMD64."
			}
			return m, nil
		}
		if m.EnvironmentOpen {
			return m.environmentUpdate(msg)
		}
		switch key {
		case "1":
			m.Focus = 0
		case "2":
			m.Focus = 1
		case "3":
			m.Focus = 2
		case "q":
			m.Close()
			return m, tea.Quit
		case "e":
			return m, m.edit()
		case "r":
			return m, m.startScan()
		case "?":
			m.Dialog = "Diagnostics\n" + strings.Join(m.Diagnostics, "\n")
			if len(m.Diagnostics) == 0 {
				m.Dialog = "No diagnostics."
			}
		case "/":
			m.Searching = true
			m.SearchMode = PathnameSearch
			m.ResultIndex = 0
			m.Search.SetValue("")
			m.Search.SetWidth(max(1, m.searchInnerWidth()-28))
			return m, tea.Batch(m.Search.Focus(), m.startSearch(false))
		case "esc":
			m.Search.SetValue("")
		case "pgdown":
			if m.Preview.More {
				m.PageIndex++
				m.Scroll = 0
				return m, m.loadPreview()
			}
		case "pgup":
			if m.PageIndex > 0 {
				m.PageIndex--
				m.Scroll = 0
				return m, m.loadPreview()
			}
		case "tab", "l":
			m.Focus = (m.Focus + 1) % 3
		case "shift+tab", "h":
			m.Focus = (m.Focus + 2) % 3
		case "j", "down":
			if m.Focus == 2 {
				rows, _ := m.browsePreviewRows(m.browseWidths()[2] - 4)
				m.Scroll = min(m.Scroll+1, max(0, len(rows)-1))
				return m, nil
			}
			m.move(1)
			return m, m.selectionChanged()
		case "k", "up":
			if m.Focus == 2 {
				m.Scroll = max(0, m.Scroll-1)
				return m, nil
			}
			m.move(-1)
			return m, m.selectionChanged()
		}
	default:
		if m.EnvironmentOpen {
			return m.environmentUpdate(msg)
		}
		if m.Searching {
			return m.searchUpdate(msg)
		}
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
		m.FileIndex = (m.FileIndex + delta + n) % n
	}
}
