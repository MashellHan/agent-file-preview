package preview

import (
	"fmt"
	"io"
	"os"
)

const maxFileSize = 10 * 1024 * 1024 // 10MB

func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func statFile(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

// readFileLimited reads a file up to maxFileSize bytes.
// Returns the data and whether the file was truncated.
func readFileLimited(path string) ([]byte, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, false, err
	}

	truncated := info.Size() > maxFileSize
	data, err := io.ReadAll(io.LimitReader(f, maxFileSize))
	if err != nil {
		return nil, false, err
	}
	return data, truncated, nil
}
