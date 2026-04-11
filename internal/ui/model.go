package ui

import (
	"errors"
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
	showInfo       bool
	showDiff       bool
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
		} else {
			// Stale render for a path we navigated away from — ensure loading is cleared
			// if no other render is pending for the current path.
			if m.previewPane.loading && m.previewPane.currentPath != msg.path {
				// A newer renderFile call will handle the current path;
				// this stale msg is safely discarded.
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
	case "O":
		return m, m.revealInFileManager()
	case "c":
		return m, m.copyPath()
	case "y":
		return m, m.copyContent()
	case "i":
		m.showInfo = !m.showInfo
		if m.showInfo {
			m.showDiff = false
			m.lastPath = "" // force re-render
			return m, m.showFileInfo()
		}
		m.lastPath = ""
		return m, m.updatePreview()
	case "D":
		m.showDiff = !m.showDiff
		if m.showDiff {
			m.showInfo = false
			m.lastPath = "" // force re-render
			return m, m.showGitDiff()
		}
		m.lastPath = ""
		return m, m.updatePreview()
	case "x":
		f, ok := m.fileList.selectedFile()
		if ok {
			m.confirmUntrack = true
			m.untrackPath = f.Path
			m.flash = fmt.Sprintf("Untrack %s? (y/n)", filepath.Base(f.Path))
		}
		return m, nil
	case "d":
		return m, m.showDirTree()
	case "s":
		m.fileList.cycleSortMode()
		return m, m.updatePreview()
	case "/":
		m.fileList.filtering = true
		m.fileList.filter = ""
		return m, nil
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
		m.showInfo = false
		m.showDiff = false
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

		lineCount := countLines(data)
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

// revealInFileManager opens the OS file manager with the file highlighted.
func (m Model) revealInFileManager() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		return nil
	}
	path := f.Path
	return func() tea.Msg {
		if err := revealInOS(path); err != nil {
			return flashMsg{text: "Reveal failed: " + err.Error()}
		}
		return flashMsg{text: "Revealed " + filepath.Base(path)}
	}
}

// revealInOS reveals a file in the OS file manager with the file highlighted.
func revealInOS(path string) error {
	var cmd *exec.Cmd
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat: %w", err)
	}
	switch runtime.GOOS {
	case "darwin":
		if info.IsDir() {
			cmd = exec.Command("open", path)
		} else {
			cmd = exec.Command("open", "-R", path) // reveal in Finder
		}
	case "linux":
		cmd = exec.Command("xdg-open", filepath.Dir(path))
	case "windows":
		if info.IsDir() {
			cmd = exec.Command("explorer", path)
		} else {
			cmd = exec.Command("explorer", "/select,", path)
		}
	default:
		cmd = exec.Command("open", path)
	}
	return cmd.Run()
}

// showFileInfo renders file metadata in the preview pane.
func (m *Model) showFileInfo() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		return nil
	}
	path := f.Path
	source := f.Source
	addedAt := f.AddedAt
	width := m.previewPane.width - 2

	return func() tea.Msg {
		content := renderFileInfo(path, source, addedAt, width)
		return renderDoneMsg{path: path, content: content}
	}
}

// renderFileInfo builds a metadata string for a file.
func renderFileInfo(path, source, addedAt string, width int) string {
	var sb strings.Builder

	labelStyle := lipgloss.NewStyle().Bold(true).Foreground(Cyan)
	valueStyle := lipgloss.NewStyle().Foreground(White)
	dimStyle := lipgloss.NewStyle().Foreground(Dim)

	info, err := os.Stat(path)
	if err != nil {
		return lipgloss.NewStyle().Foreground(Red).Render("Error: " + err.Error())
	}

	ft := preview.Detect(path)
	icon := fileIcon(ft.String())

	sb.WriteString(lipgloss.NewStyle().Bold(true).Foreground(Purple).Render("  File Information") + "\n")
	sb.WriteString(dimStyle.Render(strings.Repeat("─", min(width, 50))) + "\n\n")

	fields := []struct {
		label string
		value string
	}{
		{"Path", path},
		{"Name", filepath.Base(path)},
		{"Type", icon + " " + ft.String()},
		{"Size", formatFileSize(info.Size())},
		{"Modified", formatRelativeTime(info.ModTime()) + dimStyle.Render(" ("+info.ModTime().Format("2006-01-02 15:04:05")+")")},
		{"Source", source},
		{"Added", formatAddedAt(addedAt)},
	}

	// Line count for text files
	if ft != preview.TypeBinary && ft != preview.TypeImage && ft != preview.TypeDirectory {
		if data, err := os.ReadFile(path); err == nil {
			lineCount := countLines(data)
			wordCount := len(strings.Fields(string(data)))
			fields = append(fields, struct {
				label string
				value string
			}{"Lines", fmt.Sprintf("%d lines, %d words", lineCount, wordCount)})
		}
	}

	// Git status
	gitStatus := getGitStatus(path)
	if gitStatus != "" {
		fields = append(fields, struct {
			label string
			value string
		}{"Git", gitStatus})
	}

	for _, f := range fields {
		sb.WriteString(fmt.Sprintf("  %s  %s\n",
			labelStyle.Width(10).Render(f.label+":"),
			valueStyle.Render(f.value)))
	}

	return sb.String()
}

// formatRelativeTime formats a time as relative duration (e.g., "2 minutes ago").
func formatRelativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		m := int(d.Minutes())
		if m == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", m)
	case d < 24*time.Hour:
		h := int(d.Hours())
		if h == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", h)
	default:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}

// countLines correctly counts lines in data, returning 0 for empty data.
func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	n := strings.Count(string(data), "\n")
	if !strings.HasSuffix(string(data), "\n") {
		n++
	}
	return n
}

// formatAddedAt formats an RFC3339 timestamp as relative time with absolute fallback.
func formatAddedAt(addedAt string) string {
	t, err := time.Parse(time.RFC3339, addedAt)
	if err != nil {
		return addedAt // fallback to raw string
	}
	return formatRelativeTime(t) + lipgloss.NewStyle().Foreground(Dim).Render(" ("+t.Format("2006-01-02 15:04:05")+")")
}

// getGitStatus returns the git status of a file.
func getGitStatus(path string) string {
	dir := filepath.Dir(path)
	cmd := exec.Command("git", "-C", dir, "status", "--porcelain", "--", filepath.Base(path))
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	// Take only the first line for multi-line output
	status := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if status == "" {
		return "clean"
	}
	// Parse git status codes (2-char prefix)
	switch {
	case strings.HasPrefix(status, "??"):
		return "untracked"
	case strings.HasPrefix(status, "M") || strings.HasPrefix(status, " M"):
		// Get diff stats
		diffCmd := exec.Command("git", "-C", dir, "diff", "--numstat", "--", filepath.Base(path))
		diffOut, err := diffCmd.Output()
		if err != nil {
			return "modified"
		}
		parts := strings.Fields(strings.TrimSpace(string(diffOut)))
		if len(parts) >= 2 {
			return fmt.Sprintf("modified (+%s, -%s)", parts[0], parts[1])
		}
		return "modified"
	case strings.HasPrefix(status, "A"):
		return "added"
	case strings.HasPrefix(status, "D"):
		return "deleted"
	case strings.HasPrefix(status, "R"):
		return "renamed"
	default:
		if len(status) >= 2 {
			return strings.TrimSpace(status[:2])
		}
		return status
	}
}

// showGitDiff renders git diff of the selected file in the preview pane.
func (m *Model) showGitDiff() tea.Cmd {
	f, ok := m.fileList.selectedFile()
	if !ok {
		return nil
	}
	path := f.Path
	width := m.previewPane.width - 2

	return func() tea.Msg {
		content := renderGitDiff(path, width)
		return renderDoneMsg{path: path, content: content}
	}
}

// renderGitDiff runs git diff and returns a styled diff view.
func renderGitDiff(path string, width int) string {
	dir := filepath.Dir(path)
	name := filepath.Base(path)

	// Check if file is tracked by git
	checkCmd := exec.Command("git", "-C", dir, "ls-files", "--error-unmatch", name)
	isTracked := checkCmd.Run() == nil

	var cmd *exec.Cmd
	if isTracked {
		cmd = exec.Command("git", "-C", dir, "diff", "HEAD", "--", name)
	} else {
		cmd = exec.Command("git", "-C", dir, "diff", "--no-index", "/dev/null", path)
	}

	out, err := cmd.Output()
	if err != nil {
		// git diff returns exit code 1 when there are differences — this is normal
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && len(out) > 0 {
			// Normal: diff has changes, output is in `out`
		} else {
			errMsg := err.Error()
			if exitErr != nil && len(exitErr.Stderr) > 0 {
				errMsg = strings.TrimSpace(string(exitErr.Stderr))
			}
			if len(out) == 0 {
				return lipgloss.NewStyle().Foreground(Dim).Render("  No changes (file matches HEAD)")
			}
			// If we got output despite the error, show it but also note the error
			_ = errMsg
		}
	}

	if len(out) == 0 {
		return lipgloss.NewStyle().Foreground(Dim).Render("  No changes (file matches HEAD)")
	}

	return formatDiffOutput(string(out), width)
}

// formatDiffOutput formats git diff output with colors.
func formatDiffOutput(diff string, width int) string {
	var sb strings.Builder

	addStyle := lipgloss.NewStyle().Foreground(Green)
	delStyle := lipgloss.NewStyle().Foreground(Red)
	hunkStyle := lipgloss.NewStyle().Foreground(Cyan).Bold(true)
	headerStyle := lipgloss.NewStyle().Foreground(Purple).Bold(true)
	dimStyle := lipgloss.NewStyle().Foreground(Dim)

	sb.WriteString(headerStyle.Render("  GIT DIFF") + "\n")
	sb.WriteString(dimStyle.Render(strings.Repeat("─", min(width, 50))) + "\n")

	lines := strings.Split(diff, "\n")
	for _, line := range lines {
		runes := []rune(line)
		if len(runes) > width && width > 0 {
			line = string(runes[:width])
		}
		switch {
		case strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---"):
			sb.WriteString(dimStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "@@"):
			sb.WriteString(hunkStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "+"):
			sb.WriteString(addStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "-"):
			sb.WriteString(delStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "diff "):
			sb.WriteString(headerStyle.Render(line) + "\n")
		case strings.HasPrefix(line, "index "):
			sb.WriteString(dimStyle.Render(line) + "\n")
		default:
			sb.WriteString(line + "\n")
		}
	}

	return sb.String()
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
