package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderHeader(title string, fileCount int, width int) string {
	left := TitleStyle.Render(title)
	right := SubtitleStyle.Render(fmt.Sprintf("[%d files]", fileCount))

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}

	return left + strings.Repeat(" ", gap) + right
}
