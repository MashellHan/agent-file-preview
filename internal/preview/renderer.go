package preview

import (
	"fmt"
	"os"
	"sync"
	"time"
)

const maxCacheEntries = 50

type Renderer interface {
	Render(path string, width int) (string, error)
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

	// Read cache under RLock. We copy content+modTime under the lock to avoid
	// reading a partially-evicted entry. Note: between releasing RLock and
	// acquiring Lock below, another goroutine may also miss the cache and
	// render the same file. This is harmless since renders are idempotent —
	// both goroutines produce identical output and the second write simply
	// overwrites the first with the same content.
	cacheMu.RLock()
	if entry, ok := cache[key]; ok {
		cachedContent := entry.content
		cachedModTime := entry.modTime
		cacheMu.RUnlock()

		info, err := os.Stat(path)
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

	info, _ := os.Stat(path)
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
