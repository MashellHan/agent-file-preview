package preview

import (
	"os"

	"github.com/charmbracelet/glamour"
)

type MarkdownRenderer struct{}

func (r *MarkdownRenderer) Render(path string, width int) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return "", err
	}

	return renderer.Render(string(data))
}
