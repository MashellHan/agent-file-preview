package preview

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type DirectoryRenderer struct{}

const (
	maxDepth   = 4
	maxEntries = 200
)

func (r *DirectoryRenderer) Render(path string, width int) (string, error) {
	var sb strings.Builder
	count := 0

	fmt.Fprintf(&sb, "%s/\n", filepath.Base(path))
	if err := renderTree(&sb, path, "", 0, &count); err != nil {
		return "", err
	}

	if count >= maxEntries {
		fmt.Fprintf(&sb, "\n... (%d+ entries, showing first %d)\n", count, maxEntries)
	}

	return sb.String(), nil
}

func renderTree(sb *strings.Builder, dir string, prefix string, depth int, count *int) error {
	if depth >= maxDepth || *count >= maxEntries {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	// Filter hidden files
	var visible []os.DirEntry
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".") {
			visible = append(visible, e)
		}
	}

	for i, entry := range visible {
		*count++
		if *count > maxEntries {
			return nil
		}

		isLast := i == len(visible)-1
		connector := "├── "
		if isLast {
			connector = "└── "
		}

		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		fmt.Fprintf(sb, "%s%s%s\n", prefix, connector, name)

		if entry.IsDir() {
			newPrefix := prefix + "│   "
			if isLast {
				newPrefix = prefix + "    "
			}
			if err := renderTree(sb, filepath.Join(dir, entry.Name()), newPrefix, depth+1, count); err != nil {
				return err
			}
		}
	}
	return nil
}
