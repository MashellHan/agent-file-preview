package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func renderStatusBar(keys []keyBinding, flash string, width int) string {
	if flash != "" {
		return FlashStyle.Width(width).Render(flash)
	}

	var parts []string
	for _, k := range keys {
		key := FooterKeyStyle.Render(k.key)
		parts = append(parts, fmt.Sprintf("%s %s", key, k.desc))
	}

	bar := strings.Join(parts, "  │  ")
	return lipgloss.NewStyle().
		Foreground(Dim).
		Width(width).
		Render(bar)
}
