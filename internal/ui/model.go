package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/MashellHan/agent-file-preview/internal/preview"
	"github.com/MashellHan/agent-file-preview/internal/tracker"
	"github.com/charmbracelet/lipgloss"

	tea "github.com/charmbracelet/bubbletea"
)

type focusPane int

const (
	focusList focusPane = iota
	focusPreview
)

type Model struct {
	fileList        fileListModel
	previewPane     previewPaneModel
	focus           focusPane
	flash           string
	flashTimer      *time.Timer
	width           int
	height          int
	lastPath        string
	confirmUntrack  bool
	untrackPath     string
}

type refreshMsg struct{}
type flashClearMsg struct{}
type flashMsg struct{ text string }
type untrackDoneMsg struct{ path string }

func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return refreshMsg{}
	})
}

func flashCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return flashClearMsg{}
	})
}

func NewModel() Model {
	return Model{
		fileList:    newFileListModel(),
		previewPane: newPreviewPaneModel(),
		focus:       focusList,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadFiles(), tickCmd())
}

func (m Model) loadFiles() tea.Cmd {
	return func() tea.Msg {
		files, err := tracker.Load()
		if err != nil {
			return filesMsg{err: err}
		}
		return filesMsg{files: files}
	}
}

type filesMsg struct {
	files []tracker.TrackedFile
	err   error
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayout()
		return m, nil

	case filesMsg:
		if msg.err == nil {
			m.fileList.setFiles(msg.files)
			m.updatePreview()
		}
		return m, nil

	case refreshMsg:
		return m, tea.Batch(m.loadFiles(), tickCmd())

	case flashClearMsg:
		m.flash = ""
		return m, nil

	case flashMsg:
		m.flash = msg.text
		return m, flashCmd()

	case untrackDoneMsg:
		name := filepath.Base(msg.path)
		m.flash = "Untracked " + name
		m.lastPath = ""
		return m, tea.Batch(m.loadFiles(), flashCmd())

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "r":
		return m, m.loadFiles()
	case "tab":
		if m.focus == focusList {
			m.focus = focusPreview
		} else {
			m.focus = focusList
		}
		return m, nil
	}

	// Untrack confirmation mode
	if m.confirmUntrack {
		switch key {
		case "y":
			path := m.untrackPath
			m.confirmUntrack = false
			m.untrackPath = ""
			return m, func() tea.Msg {
				if err := tracker.Remove(path); err != nil {
					return flashMsg{text: "Untrack failed: " + err.Error()}
				}
				return untrackDoneMsg{path: path}
			}
		case "n", "esc":
			m.confirmUntrack = false
			m.untrackPath = ""
			m.flash = ""
			return m, nil
		default:
			return m, nil
		}
	}

	// Filter mode
	if m.fileList.filtering {
		switch key {
		case "esc":
			m.fileList.filtering = false
			m.fileList.filter = ""
			m.fileList.cursor = 0
			m.updatePreview()
			return m, nil
		case "enter":
			m.fileList.filtering = false
			m.fileList.cursor = 0
			m.updatePreview()
			return m, nil
		case "backspace":
			if len(m.fileList.filter) > 0 {
				m.fileList.filter = m.fileList.filter[:len(m.fileList.filter)-1]
				m.fileList.cursor = 0
				m.updatePreview()
			}
			return m, nil
		default:
			if len(key) == 1 {
				m.fileList.filter += key
				m.fileList.cursor = 0
				m.updatePreview()
			}
			return m, nil
		}
	}

	if m.focus == focusList {
		return m.handleListKey(key)
	}
	return m.handlePreviewKey(msg)
}

func (m Model) handleListKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		m.fileList.moveDown()
		m.updatePreview()
	case "k", "up":
		m.fileList.moveUp()
		m.updatePreview()
	case "enter":
		m.focus = focusPreview
		m.updatePreview()
	case "o":
		return m, m.openFile()
	case "c":
		return m, m.copyPath()
	case "y":
		return m, m.copyContent()
	case "x":
		f := m.fileList.selectedFile()
		if f != nil {
			m.confirmUntrack = true
			m.untrackPath = f.Path
			m.flash = fmt.Sprintf("Untrack %s? (y/n)", filepath.Base(f.Path))
		}
	case "d":
		m.showDirTree()
	case "/":
		m.fileList.filtering = true
		m.fileList.filter = ""
	case "esc":
		if m.fileList.filter != "" {
			m.fileList.filter = ""
			m.fileList.cursor = 0
			m.updatePreview()
		}
	}
	return m, nil
}

func (m Model) handlePreviewKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		m.focus = focusList
		return m, nil
	case "j", "down":
		m.previewPane.viewport.LineDown(1)
	case "k", "up":
		m.previewPane.viewport.LineUp(1)
	case "g":
		m.previewPane.viewport.GotoTop()
	case "G":
		m.previewPane.viewport.GotoBottom()
	case "d":
		m.previewPane.viewport.HalfViewDown()
	case "u":
		m.previewPane.viewport.HalfViewUp()
	default:
		var cmd tea.Cmd
		m.previewPane.viewport, cmd = m.previewPane.viewport.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) updateLayout() {
	if m.width < 60 {
		// Single pane mode
		m.fileList.width = m.width
		m.fileList.height = m.height - 2
	} else {
		leftW := m.width * 30 / 100
		rightW := m.width - leftW - 1

		m.fileList.width = leftW
		m.fileList.height = m.height - 4

		m.previewPane.setSize(rightW-2, m.height-6)
	}
}

func (m *Model) updatePreview() {
	f := m.fileList.selectedFile()
	if f == nil {
		m.previewPane.setContent("", "No file selected")
		return
	}
	if f.Path != m.lastPath {
		m.lastPath = f.Path
		m.previewPane.renderFile(f.Path)
	}
}

func (m *Model) showDirTree() {
	f := m.fileList.selectedFile()
	if f == nil {
		return
	}
	m.lastPath = "" // force re-render
	// Temporarily change to directory rendering
	m.previewPane.currentPath = ""
	m.previewPane.renderFile(f.Path)
}

func (m Model) openFile() tea.Cmd {
	f := m.fileList.selectedFile()
	if f == nil {
		return nil
	}
	return func() tea.Msg {
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", f.Path)
		case "linux":
			cmd = exec.Command("xdg-open", f.Path)
		case "windows":
			cmd = exec.Command("cmd", "/c", "start", "", f.Path)
		default:
			cmd = exec.Command("open", f.Path)
		}
		if err := cmd.Run(); err != nil {
			return flashMsg{text: "Error: " + err.Error()}
		}
		return flashMsg{text: "Opened " + f.Path}
	}
}

func (m Model) copyPath() tea.Cmd {
	f := m.fileList.selectedFile()
	if f == nil {
		return nil
	}
	return func() tea.Msg {
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("pbcopy")
		case "linux":
			cmd = exec.Command("xclip", "-selection", "clipboard")
		default:
			cmd = exec.Command("pbcopy")
		}
		pipe, err := cmd.StdinPipe()
		if err != nil {
			return flashMsg{text: "Copy failed: " + err.Error()}
		}
		if err := cmd.Start(); err != nil {
			return flashMsg{text: "Copy failed: " + err.Error()}
		}
		pipe.Write([]byte(f.Path))
		pipe.Close()
		cmd.Wait()
		return flashMsg{text: "Copied!"}
	}
}

func (m Model) copyContent() tea.Cmd {
	f := m.fileList.selectedFile()
	if f == nil {
		return nil
	}
	return func() tea.Msg {
		ft := preview.Detect(f.Path)
		if ft == preview.TypeBinary || ft == preview.TypeImage {
			return flashMsg{text: "Cannot copy binary content"}
		}

		data, err := os.ReadFile(f.Path)
		if err != nil {
			return flashMsg{text: "Read failed: " + err.Error()}
		}

		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("pbcopy")
		case "linux":
			cmd = exec.Command("xclip", "-selection", "clipboard")
		default:
			cmd = exec.Command("pbcopy")
		}
		pipe, err := cmd.StdinPipe()
		if err != nil {
			return flashMsg{text: "Copy failed: " + err.Error()}
		}
		if err := cmd.Start(); err != nil {
			return flashMsg{text: "Copy failed: " + err.Error()}
		}
		pipe.Write(data)
		pipe.Close()
		cmd.Wait()

		lineCount := strings.Count(string(data), "\n") + 1
		return flashMsg{text: fmt.Sprintf("Copied %d lines", lineCount)}
	}
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	header := renderHeader("Agent File Preview", len(m.fileList.filteredFiles()), m.width)

	keys := globalKeys
	if m.focus == focusPreview {
		keys = previewKeys
	}
	footer := renderStatusBar(keys, m.flash, m.width)

	if m.width < 60 {
		// Single pane - show list only
		body := m.fileList.view()
		return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	}

	leftW := m.width * 30 / 100
	rightW := m.width - leftW - 3

	leftBorder := InactivePaneBorder
	rightBorder := InactivePaneBorder
	if m.focus == focusList {
		leftBorder = ActivePaneBorder
	} else {
		rightBorder = ActivePaneBorder
	}

	bodyH := m.height - 4
	if bodyH < 1 {
		bodyH = 1
	}

	left := leftBorder.
		Width(leftW - 2).
		Height(bodyH).
		Render(m.fileList.view())

	right := rightBorder.
		Width(rightW - 2).
		Height(bodyH).
		Render(m.previewPane.view())

	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}
