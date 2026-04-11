package preview

import (
	"fmt"
	"sync"
	"time"
)

const maxCacheEntries = 50

type Renderer interface {
	Render(path string, width int) (string, error)
}

type cacheKey struct {
	path  string
	width int
}

func makeCacheKey(path string, width int) string {
	return fmt.Sprintf("%s:%d", path, width)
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
	key := makeCacheKey(path, width)

	cacheMu.RLock()
	if entry, ok := cache[key]; ok {
		// Copy content under lock to avoid TOCTOU race
		cachedContent := entry.content
		cachedModTime := entry.modTime
		cacheMu.RUnlock()

		info, err := statFile(path)
		if err == nil && info.ModTime().Equal(cachedModTime) {
			return cachedContent, nil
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
	if _, exists := cache[key]; !exists {
		cacheOrder = append(cacheOrder, key)
	} else {
		// Move to end for LRU ordering
		for i, k := range cacheOrder {
			if k == key {
				cacheOrder = append(cacheOrder[:i], cacheOrder[i+1:]...)
				cacheOrder = append(cacheOrder, key)
				break
			}
		}
	}
	cache[key] = cachedEntry{content: content, modTime: modTime}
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
