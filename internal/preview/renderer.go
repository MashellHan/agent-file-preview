package preview

import (
	"sync"
	"time"
)

const maxCacheEntries = 50

type Renderer interface {
	Render(path string, width int) (string, error)
}

type cachedEntry struct {
	content string
	modTime time.Time
}

var (
	cache      = make(map[string]cachedEntry)
	cacheOrder []string
	cacheMu    sync.RWMutex
)

func GetRenderer(ft FileType) Renderer {
	switch ft {
	case TypeMarkdown:
		return &MarkdownRenderer{}
	case TypeCode:
		return &CodeRenderer{}
	case TypeJSON:
		return &CodeRenderer{}
	case TypeYAML:
		return &CodeRenderer{}
	case TypeDirectory:
		return &DirectoryRenderer{}
	case TypeImage:
		return &ImageRenderer{}
	case TypeBinary:
		return &BinaryRenderer{}
	default:
		return &PlainTextRenderer{}
	}
}

func RenderCached(path string, width int) (string, error) {
	ft := Detect(path)
	renderer := GetRenderer(ft)
	return renderWithCache(path, width, renderer)
}

func renderWithCache(path string, width int, renderer Renderer) (string, error) {
	cacheMu.RLock()
	if entry, ok := cache[path]; ok {
		cacheMu.RUnlock()
		info, err := statFile(path)
		if err == nil && info.ModTime().Equal(entry.modTime) {
			return entry.content, nil
		}
	} else {
		cacheMu.RUnlock()
	}

	content, err := renderer.Render(path, width)
	if err != nil {
		return "", err
	}

	info, _ := statFile(path)
	var modTime time.Time
	if info != nil {
		modTime = info.ModTime()
	}

	cacheMu.Lock()
	if _, exists := cache[path]; !exists {
		cacheOrder = append(cacheOrder, path)
	}
	cache[path] = cachedEntry{content: content, modTime: modTime}
	for len(cache) > maxCacheEntries && len(cacheOrder) > 0 {
		oldest := cacheOrder[0]
		cacheOrder = cacheOrder[1:]
		delete(cache, oldest)
	}
	cacheMu.Unlock()

	return content, nil
}

func ClearCache() {
	cacheMu.Lock()
	cache = make(map[string]cachedEntry)
	cacheOrder = nil
	cacheMu.Unlock()
}
