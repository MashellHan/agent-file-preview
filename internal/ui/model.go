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
	fileList       fileListModel
	previewPane    previewPaneModel
	focus          focusPane
	flash          string
	width          int
	height         int
	lastPath       string
	confirmUntrack bool
	untrackPath    string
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
			cmd := m.updatePreview()
			return m, cmd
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

	case renderDoneMsg:
		if msg.path == m.previewPane.currentPath {
			if msg.err != nil {
				m.previewPane.setContent(msg.path, lipgloss.NewStyle().Foreground(Red).Render("Error: "+msg.err.Error()))
			} else {
				m.previewPane.setContent(msg.path, msg.content)
			}
		}
		return m, nil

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
			return m, m.updatePreview()
		case "enter":
			m.fileList.filtering = false
			m.fileList.cursor = 0
			return m, m.updatePreview()
		case "backspace":
			if len(m.fileList.filter) > 0 {
				m.fileList.filter = m.fileList.filter[:len(m.fileList.filter)-1]
				m.fileList.cursor = 0
				return m, m.updatePreview()
			}
			return m, nil
		default:
			if len([]rune(key)) == 1 {
				m.fileList.filter += key
				m.fileList.cursor = 0
				return m, m.updatePreview()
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
		return m, m.updatePreview()
	case "k", "up":
		m.fileList.moveUp()
		return m, m.updatePreview()
	case "enter":
		m.focus = focusPreview
		return m, m.updatePreview()
	case "o":
		return m, m.openFile()
	case "c":
		return m, m.copyPath()
	case "y":
		return m, m.copyContent()
	case "x":
		f, ok := m.fileList.selectedFile()
		if ok {
			m.confirmUntrack = true
			m.untrackPath = f.Path
			m.flash = fmt.Sprintf("Untrack %s? (y/n)", filepath.Base(f.Path))
		}
	case "d":
		return m, m.showDirTree()
	case "s":
		m.fileList.cycleSortMode()
		return m, m.updatePreview()
	case "/":
		m.fileList.filtering = true
		m.fileList.filter = ""
	case "esc":
		if m.fileList.filter != "" {
			m.fileList.filter = ""
			m.fileList.cursor = 0
			return m, m.updatePreview()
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

func (m *Model) updatePreview() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		m.previewPane.setContent("", "No file selected")
		return nil
	}
	if f.Path != m.lastPath {
		m.lastPath = f.Path
		return m.previewPane.renderFile(f.Path)
	}
	return nil
}

func (m *Model) showDirTree() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		return nil
	}
	m.lastPath = "" // force re-render
	dirPath := filepath.Dir(f.Path)
	if info, err := os.Stat(f.Path); err == nil && info.IsDir() {
		dirPath = f.Path
	}
	return m.previewPane.renderFileAs(dirPath, preview.TypeDirectory)
}

func (m Model) openFile() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		return nil
	}
	path := f.Path
	return func() tea.Msg {
		if err := openInOS(path); err != nil {
			return flashMsg{text: "Error: " + err.Error()}
		}
		return flashMsg{text: "Opened " + path}
	}
}

func (m Model) copyPath() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		return nil
	}
	path := f.Path
	return func() tea.Msg {
		if err := writeToClipboard([]byte(path)); err != nil {
			return flashMsg{text: "Copy failed: " + err.Error()}
		}
		return flashMsg{text: "Copied!"}
	}
}

func (m Model) copyContent() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		return nil
	}
	path := f.Path
	return func() tea.Msg {
		ft := preview.Detect(path)
		if ft == preview.TypeBinary || ft == preview.TypeImage {
			return flashMsg{text: "Cannot copy binary content"}
		}

		const maxCopySize = 10 * 1024 * 1024 // 10MB
		info, err := os.Stat(path)
		if err != nil {
			return flashMsg{text: "Read failed: " + err.Error()}
		}
		if info.Size() > maxCopySize {
			return flashMsg{text: "File too large to copy (>10MB)"}
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return flashMsg{text: "Read failed: " + err.Error()}
		}

		if err := writeToClipboard(data); err != nil {
			return flashMsg{text: "Copy failed: " + err.Error()}
		}

		lineCount := strings.Count(string(data), "\n") + 1
		return flashMsg{text: fmt.Sprintf("Copied %d lines", lineCount)}
	}
}

// openInOS opens a file or directory using the platform's default handler.
func openInOS(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "linux":
		cmd = exec.Command("xdg-open", path)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", path)
	default:
		cmd = exec.Command("open", path)
	}
	return cmd.Run()
}

// writeToClipboard writes data to the system clipboard.
func writeToClipboard(data []byte) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "linux":
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			cmd = exec.Command("wl-copy")
		} else {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		}
	default:
		cmd = exec.Command("pbcopy")
	}
	pipe, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("stdin pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start clipboard cmd: %w", err)
	}
	if _, err := pipe.Write(data); err != nil {
		return fmt.Errorf("write to clipboard: %w", err)
	}
	if err := pipe.Close(); err != nil {
		return fmt.Errorf("close pipe: %w", err)
	}
	return cmd.Wait()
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
