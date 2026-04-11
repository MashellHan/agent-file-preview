package preview

import (
	"sync"

	"github.com/charmbracelet/glamour"
)

type MarkdownRenderer struct{}

var (
	glamourCache   *glamour.TermRenderer
	glamourWidth   int
	glamourCacheMu sync.Mutex
)

func getGlamourRenderer(width int) (*glamour.TermRenderer, error) {
	glamourCacheMu.Lock()
	defer glamourCacheMu.Unlock()

	if glamourCache != nil && glamourWidth == width {
		return glamourCache, nil
	}

	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return nil, err
	}
	glamourCache = r
	glamourWidth = width
	return r, nil
}

func (r *MarkdownRenderer) Render(path string, width int) (string, error) {
	data, truncated, err := readFileLimited(path)
	if err != nil {
		return "", err
	}

	renderer, err := getGlamourRenderer(width)
	if err != nil {
		return "", err
	}

	result, err := renderer.Render(string(data))
	if err != nil {
		return "", err
	}

	if truncated {
		result += "\n\n... (file truncated at 10MB)"
	}
	return result, nil
}
