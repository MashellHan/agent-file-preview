package ui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MashellHan/agent-file-preview/internal/tracker"
	"github.com/charmbracelet/lipgloss"
)

type sortMode int

const (
	sortByName sortMode = iota
	sortByModified
	sortByType
	sortBySize
	sortModeCount // sentinel for cycling
)

func (s sortMode) String() string {
	switch s {
	case sortByName:
		return "name"
	case sortByModified:
		return "modified"
	case sortByType:
		return "type"
	case sortBySize:
		return "size"
	default:
		return "name"
	}
}

type fileListModel struct {
	files        []tracker.TrackedFile
	cursor       int
	scrollOffset int
	filter       string
	filtering    bool
	height       int
	width        int
	sortMode     sortMode
}

func newFileListModel() fileListModel {
	return fileListModel{cursor: 0, sortMode: sortByModified}
}

func (m *fileListModel) setFiles(files []tracker.TrackedFile) {
	m.files = files
	m.sortFiles()
	if m.cursor >= len(m.files) {
		m.cursor = max(0, len(m.files)-1)
	}
	m.adjustScroll()
}

func (m *fileListModel) cycleSortMode() {
	m.sortMode = (m.sortMode + 1) % sortModeCount
	m.sortFiles()
	m.cursor = 0
	m.adjustScroll()
}

func (m *fileListModel) sortFiles() {
	sorted := make([]tracker.TrackedFile, len(m.files))
	copy(sorted, m.files)

	switch m.sortMode {
	case sortByName:
		sort.Slice(sorted, func(i, j int) bool {
			return strings.ToLower(filepath.Base(sorted[i].Path)) < strings.ToLower(filepath.Base(sorted[j].Path))
		})
	case sortByModified:
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].AddedAt > sorted[j].AddedAt // newest first
		})
	case sortByType:
		sort.Slice(sorted, func(i, j int) bool {
			if sorted[i].FileType == sorted[j].FileType {
				return strings.ToLower(filepath.Base(sorted[i].Path)) < strings.ToLower(filepath.Base(sorted[j].Path))
			}
			return sorted[i].FileType < sorted[j].FileType
		})
	case sortBySize:
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Size > sorted[j].Size // largest first
		})
	}

	m.files = sorted
}

func (m *fileListModel) filteredFiles() []tracker.TrackedFile {
	if m.filter == "" {
		return m.files
	}
	var result []tracker.TrackedFile
	lower := strings.ToLower(m.filter)
	for _, f := range m.files {
		if strings.Contains(strings.ToLower(filepath.Base(f.Path)), lower) ||
			strings.Contains(strings.ToLower(f.Path), lower) {
			result = append(result, f)
		}
	}
	return result
}

func (m *fileListModel) selectedFile() (tracker.TrackedFile, bool) {
	files := m.filteredFiles()
	if m.cursor >= 0 && m.cursor < len(files) {
		return files[m.cursor], true
	}
	return tracker.TrackedFile{}, false
}

func (m *fileListModel) moveUp() {
	if m.cursor > 0 {
		m.cursor--
		m.adjustScroll()
	}
}

func (m *fileListModel) moveDown() {
	files := m.filteredFiles()
	if m.cursor < len(files)-1 {
		m.cursor++
		m.adjustScroll()
	}
}

func (m *fileListModel) adjustScroll() {
	visibleRows := m.height - 2 // account for header line + filter
	if visibleRows < 1 {
		visibleRows = 1
	}
	if m.cursor < m.scrollOffset {
		m.scrollOffset = m.cursor
	}
	if m.cursor >= m.scrollOffset+visibleRows {
		m.scrollOffset = m.cursor - visibleRows + 1
	}
}

func (m *fileListModel) view() string {
	files := m.filteredFiles()
	var sb strings.Builder

	if m.filtering {
		fmt.Fprintf(&sb, "Filter: %s█\n", m.filter)
	} else if m.filter != "" {
		fmt.Fprintf(&sb, "Filter: %s (esc to clear)\n", m.filter)
	} else {
		fmt.Fprintf(&sb, "Files [▼ %s]\n", m.sortMode)
	}

	visibleRows := m.height - 2
	if visibleRows < 1 {
		visibleRows = 1
	}

	if len(files) == 0 {
		sb.WriteString(lipgloss.NewStyle().Foreground(Dim).Render("  No files found"))
		return sb.String()
	}

	end := m.scrollOffset + visibleRows
	if end > len(files) {
		end = len(files)
	}

	for i := m.scrollOffset; i < end; i++ {
		f := files[i]
		name := filepath.Base(f.Path)
		icon := fileIcon(f.FileType)
		line := fmt.Sprintf(" %s %s", icon, name)

		if i == m.cursor {
			line = SelectedRowStyle.Width(m.width - 2).Render(line)
		} else {
			line = NormalRowStyle.Width(m.width - 2).Render(line)
		}
		sb.WriteString(line + "\n")
	}

	return sb.String()
}
