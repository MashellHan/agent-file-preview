package ui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	Purple = lipgloss.Color("#7D56F4")
	Green  = lipgloss.Color("#04B575")
	Red    = lipgloss.Color("#FF4672")
	Yellow = lipgloss.Color("#FFCC00")
	Gray   = lipgloss.Color("#626262")
	White  = lipgloss.Color("#FAFAFA")
	Dim    = lipgloss.Color("#888888")
	Cyan   = lipgloss.Color("#00CED1")
	BgDark = lipgloss.Color("#1E1E2E")

	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(White).
			Background(Purple).
			Padding(0, 2)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(Dim)

	SelectedRowStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("#3B3B5C")).
				Foreground(White)

	NormalRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#CCCCCC"))

	ActivePaneBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Purple)

	InactivePaneBorder = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(Gray)

	FooterStyle = lipgloss.NewStyle().
			Foreground(Dim)

	FooterKeyStyle = lipgloss.NewStyle().
			Foreground(Purple).
			Bold(true)

	FileIconStyle = lipgloss.NewStyle().
			Foreground(Yellow)

	FlashStyle = lipgloss.NewStyle().
			Foreground(Green).
			Bold(true)
)

func fileIcon(fileType string) string {
	switch fileType {
	case "markdown":
		return "📄"
	case "code":
		return "📝"
	case "json", "yaml":
		return "⚙️"
	case "directory":
		return "📁"
	case "image":
		return "🖼️"
	case "binary":
		return "📦"
	case "plaintext":
		return "📃"
	default:
		return "📃"
	}
}
