package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MashellHan/agent-file-preview/internal/preview"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"

	tea "github.com/charmbracelet/bubbletea"
)

// renderDoneMsg carries the result of async file rendering.
type renderDoneMsg struct {
	path    string
	content string
	err     error
}

type previewPaneModel struct {
	viewport    viewport.Model
	currentPath string
	loading     bool
	width       int
	height      int
	ready       bool
}

func newPreviewPaneModel() previewPaneModel {
	return previewPaneModel{}
}

func (m *previewPaneModel) setSize(width, height int) {
	m.width = width
	m.height = height
	if !m.ready {
		m.viewport = viewport.New(width, height)
		m.ready = true
	} else {
		m.viewport.Width = width
		m.viewport.Height = height
	}
}

func (m *previewPaneModel) setContent(path string, content string) {
	m.currentPath = path
	m.loading = false
	m.viewport.SetContent(content)
	m.viewport.GotoTop()
}

func (m *previewPaneModel) renderFile(path string) {
	if path == "" {
		m.setContent("", "No file selected")
		return
	}
	if path == m.currentPath {
		return
	}

	m.loading = true
	m.currentPath = path

	content, err := preview.RenderCached(path, m.width-2)
	if err != nil {
		m.setContent(path, lipgloss.NewStyle().Foreground(Red).Render("Error: "+err.Error()))
		return
	}
	m.setContent(path, content)
}

// renderFileAs renders a path with a forced file type (e.g., force directory tree view).
func (m *previewPaneModel) renderFileAs(path string, ft preview.FileType) {
	m.loading = true
	m.currentPath = path

	renderer := preview.GetRenderer(ft)
	content, err := renderer.Render(path, m.width-2)
	if err != nil {
		m.setContent(path, lipgloss.NewStyle().Foreground(Red).Render("Error: "+err.Error()))
		return
	}
	m.setContent(path, content)
}

func (m *previewPaneModel) renderHeader() string {
	if m.currentPath == "" {
		return lipgloss.NewStyle().Foreground(Dim).Render("No file selected")
	}

	name := filepath.Base(m.currentPath)
	ft := preview.Detect(m.currentPath)
	icon := fileIcon(ft.String())

	var sizeStr string
	if info, err := os.Stat(m.currentPath); err == nil {
		sizeStr = formatFileSize(info.Size())
	}

	scrollPct := 0
	if m.ready {
		scrollPct = int(m.viewport.ScrollPercent() * 100)
	}

	nameStyle := lipgloss.NewStyle().Bold(true).Foreground(White)
	dimStyle := lipgloss.NewStyle().Foreground(Dim)

	parts := []string{
		icon + " " + nameStyle.Render(name),
		dimStyle.Render(ft.String()),
	}
	if sizeStr != "" {
		parts = append(parts, dimStyle.Render(sizeStr))
	}
	parts = append(parts, dimStyle.Render(fmt.Sprintf("%d%%", scrollPct)))

	return strings.Join(parts, dimStyle.Render("  |  "))
}

func formatFileSize(size int64) string {
	switch {
	case size < 1024:
		return fmt.Sprintf("%d B", size)
	case size < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	case size < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	default:
		return fmt.Sprintf("%.1f GB", float64(size)/(1024*1024*1024))
	}
}

func (m *previewPaneModel) view() string {
	if m.loading {
		return "Loading..."
	}
	if !m.ready {
		return ""
	}

	var sb strings.Builder

	// Preview header with breadcrumb + scroll indicator
	header := m.renderHeader()
	sb.WriteString(header + "\n")
	sb.WriteString(m.viewport.View())

	return sb.String()
}
