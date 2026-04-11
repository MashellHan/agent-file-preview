package preview

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetect(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		content  string
		expected FileType
	}{
		{"markdown .md", "readme.md", "# Title", TypeMarkdown},
		{"markdown .markdown", "doc.markdown", "# Title", TypeMarkdown},
		{"go code", "main.go", "package main", TypeCode},
		{"python code", "app.py", "print('hi')", TypeCode},
		{"javascript", "index.js", "const x = 1", TypeCode},
		{"typescript", "app.ts", "const x: number = 1", TypeCode},
		{"rust", "lib.rs", "fn main() {}", TypeCode},
		{"json", "config.json", `{"key":"value"}`, TypeJSON},
		{"yaml", "config.yaml", "key: value", TypeYAML},
		{"yml", "docker-compose.yml", "services:", TypeYAML},
		{"toml", "Cargo.toml", "[package]", TypeCode},
		{"image png", "photo.png", "fake", TypeImage},
		{"image jpg", "photo.jpg", "fake", TypeImage},
		{"plain text", "notes.txt", "hello world", TypePlainText},
		{"unknown ext valid utf8", "data.xyz", "hello", TypePlainText},
		{"case insensitive", "README.MD", "# Title", TypeMarkdown},
	}

	tmpDir := t.TempDir()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tmpDir, tt.filename)
			os.WriteFile(path, []byte(tt.content), 0644)
			result := Detect(path)
			if result != tt.expected {
				t.Errorf("Detect(%s) = %v, want %v", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestDetect_Directory(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "mydir")
	os.Mkdir(subDir, 0755)

	if result := Detect(subDir); result != TypeDirectory {
		t.Errorf("Detect(dir) = %v, want TypeDirectory", result)
	}
}

func TestDetect_Binary(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "data.bin")
	os.WriteFile(path, []byte{0x00, 0xFF, 0xFE, 0x80, 0x81}, 0644)

	if result := Detect(path); result != TypeBinary {
		t.Errorf("Detect(binary) = %v, want TypeBinary", result)
	}
}

func TestDetect_NonExistent(t *testing.T) {
	result := Detect("/nonexistent/path/file.xyz")
	if result != TypePlainText {
		t.Errorf("Detect(nonexistent) = %v, want TypePlainText", result)
	}
}
