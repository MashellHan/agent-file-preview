package preview

import (
	"os"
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
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	renderer, err := getGlamourRenderer(width)
	if err != nil {
		return "", err
	}

	return renderer.Render(string(data))
}
