package tui

import (
	"context"
	"os"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"cfgm/internal/catalog"
	"cfgm/internal/discovery"
	"cfgm/internal/files"
)

type Model struct {
	Apps                       []discovery.Application
	Catalog                    *catalog.Document
	Diagnostics                []string
	AppIndex, FileIndex, Focus int
	Width, Height              int
	Dialog                     string
	DialogScroll               int
	CatalogOpen, Saving        bool
	OpeningCatalog             bool
	HelpOpen                   bool
	HelpScroll                 int
	CatalogIndex               int
	Form                       *CatalogForm
	confirm                    func() tea.Cmd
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
	styles := input.Styles()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(lipgloss.Color("#c0caf5")).Background(lipgloss.Color("#1a1b26"))
	styles.Focused.Prompt = styles.Focused.Text.Foreground(lipgloss.Color("#7aa2f7"))
	styles.Blurred = styles.Focused
	input.SetStyles(styles)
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
	case catalogReadyMsg:
		return m, m.catalogReady(msg)
	case CatalogEditorDoneMsg:
		m.catalogEditorDone(msg)
		return m, m.startScan()
	case savedMsg:
		m.Saving = false
		if msg.Err != nil {
			m.Dialog = msg.Err.Error()
		} else {
			m.Catalog = msg.Document
			m.Form = nil
			m.CatalogIndex = min(m.CatalogIndex, max(0, len(m.Catalog.Entries)-1))
			m.Dialog = "Catalog saved. Refreshing discovery."
			return m, m.startScan()
		}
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
		if m.Saving || m.OpeningCatalog {
			return m, nil
		}
		if key == "ctrl+o" {
			if m.Form != nil {
				m.Dialog = "Save or cancel the catalog draft before opening the config file."
				m.DialogScroll = 0
				return m, nil
			}
			if m.confirm != nil {
				return m, nil
			}
			m.Dialog = ""
			m.DialogScroll = 0
			return m, m.openConfig()
		}
		if m.Dialog != "" {
			if key == "j" || key == "down" {
				m.DialogScroll = min(m.DialogScroll+1, max(0, len(strings.Split(m.Dialog, "\n"))-1))
				return m, nil
			}
			if key == "k" || key == "up" {
				m.DialogScroll = max(0, m.DialogScroll-1)
				return m, nil
			}
			if m.confirm != nil && key == "y" {
				action := m.confirm
				m.confirm = nil
				m.Dialog = ""
				m.DialogScroll = 0
				return m, action()
			}
			if key == "esc" || key == "enter" {
				m.Dialog = ""
				m.DialogScroll = 0
				m.confirm = nil
			}
			return m, nil
		}
		if m.Form != nil {
			return m.formUpdate(msg)
		}
		if m.CatalogOpen {
			return m.catalogUpdate(key)
		}
		if m.Searching {
			return m.searchUpdate(msg)
		}
		switch key {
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
		case "c":
			m.CatalogOpen = true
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
				width := (m.Width - 6) / 3
				if m.Width < 90 {
					width = m.Width - 2
				}
				m.Scroll = min(m.Scroll+1, max(0, len(strings.Split(ansi.Hardwrap(m.Preview.Styled, max(1, width), true), "\n"))-1))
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
		if m.Form != nil {
			return m.formUpdate(msg)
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
