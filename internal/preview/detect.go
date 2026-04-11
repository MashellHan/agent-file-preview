package preview

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type FileType int

const (
	TypeMarkdown FileType = iota
	TypeCode
	TypeJSON
	TypeYAML
	TypePlainText
	TypeDirectory
	TypeImage
	TypeBinary
)

func (ft FileType) String() string {
	switch ft {
	case TypeMarkdown:
		return "markdown"
	case TypeCode:
		return "code"
	case TypeJSON:
		return "json"
	case TypeYAML:
		return "yaml"
	case TypePlainText:
		return "plaintext"
	case TypeDirectory:
		return "directory"
	case TypeImage:
		return "image"
	case TypeBinary:
		return "binary"
	default:
		return "unknown"
	}
}

var extMap = map[string]FileType{
	".md":       TypeMarkdown,
	".markdown": TypeMarkdown,
	".go":       TypeCode,
	".py":       TypeCode,
	".js":       TypeCode,
	".ts":       TypeCode,
	".tsx":      TypeCode,
	".jsx":      TypeCode,
	".rs":       TypeCode,
	".java":     TypeCode,
	".c":        TypeCode,
	".cpp":      TypeCode,
	".h":        TypeCode,
	".hpp":      TypeCode,
	".rb":       TypeCode,
	".sh":       TypeCode,
	".bash":     TypeCode,
	".zsh":      TypeCode,
	".swift":    TypeCode,
	".kt":       TypeCode,
	".php":      TypeCode,
	".lua":      TypeCode,
	".r":        TypeCode,
	".sql":      TypeCode,
	".css":      TypeCode,
	".scss":     TypeCode,
	".html":     TypeCode,
	".xml":      TypeCode,
	".proto":    TypeCode,
	".tf":       TypeCode,
	".json":     TypeJSON,
	".yaml":     TypeYAML,
	".yml":      TypeYAML,
	".toml":     TypeCode,
	".png":      TypeImage,
	".jpg":      TypeImage,
	".jpeg":     TypeImage,
	".gif":      TypeImage,
	".bmp":      TypeImage,
	".webp":     TypeImage,
	".svg":      TypeImage,
}

func Detect(path string) FileType {
	info, err := os.Stat(path)
	if err != nil {
		return TypePlainText
	}
	if info.IsDir() {
		return TypeDirectory
	}

	ext := strings.ToLower(filepath.Ext(path))
	if ft, ok := extMap[ext]; ok {
		return ft
	}

	f, err := os.Open(path)
	if err != nil {
		return TypePlainText
	}
	defer f.Close()

	data := make([]byte, 8192)
	n, err := io.ReadFull(f, data)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return TypePlainText
	}
	data = data[:n]
	if utf8.Valid(data) {
		return TypePlainText
	}
	return TypeBinary
}
