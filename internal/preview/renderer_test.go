package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownRenderer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.md")
	os.WriteFile(path, []byte("# Hello World\n\nThis is **bold** text."), 0644)

	r := &MarkdownRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if result == "" {
		t.Error("expected non-empty rendered markdown")
	}
	if !strings.Contains(result, "Hello World") {
		t.Error("rendered output should contain 'Hello World'")
	}
}

func TestCodeRenderer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.go")
	os.WriteFile(path, []byte("package main\n\nfunc main() {\n\tprintln(\"hello\")\n}"), 0644)

	r := &CodeRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if result == "" {
		t.Error("expected non-empty rendered code")
	}
}

func TestPlainTextRenderer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(path, []byte("line one\nline two\nline three"), 0644)

	r := &PlainTextRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if !strings.Contains(result, "1 │ line one") {
		t.Errorf("expected line numbers, got: %s", result[:50])
	}
}

func TestDirectoryRenderer(t *testing.T) {
	tmpDir := t.TempDir()
	os.WriteFile(filepath.Join(tmpDir, "a.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(tmpDir, "b.go"), []byte("b"), 0644)
	os.Mkdir(filepath.Join(tmpDir, "sub"), 0755)
	os.WriteFile(filepath.Join(tmpDir, "sub", "c.md"), []byte("c"), 0644)

	r := &DirectoryRenderer{}
	result, err := r.Render(tmpDir, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if !strings.Contains(result, "a.txt") {
		t.Error("should contain a.txt")
	}
	if !strings.Contains(result, "sub/") {
		t.Error("should contain sub/")
	}
}

func TestBinaryRenderer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.bin")
	os.WriteFile(path, []byte{0x00, 0xFF, 0xFE, 0x01, 0x02}, 0644)

	r := &BinaryRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if !strings.Contains(result, "Binary file") {
		t.Error("should contain 'Binary file' header")
	}
	if !strings.Contains(result, "Hex dump") {
		t.Error("should contain hex dump")
	}
}

func TestImageRenderer(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.png")
	os.WriteFile(path, []byte("fake png data"), 0644)

	r := &ImageRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if !strings.Contains(result, "Image") {
		t.Error("should contain 'Image' header")
	}
}

func TestRenderCached(t *testing.T) {
	ClearCache()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(path, []byte("hello world"), 0644)

	result1, err := RenderCached(path, 80)
	if err != nil {
		t.Fatalf("first render: %v", err)
	}

	result2, err := RenderCached(path, 80)
	if err != nil {
		t.Fatalf("second render: %v", err)
	}

	if result1 != result2 {
		t.Error("cached render should return same result")
	}
}

func TestGetRenderer(t *testing.T) {
	tests := []struct {
		ft       FileType
		expected string
	}{
		{TypeMarkdown, "*preview.MarkdownRenderer"},
		{TypeCode, "*preview.CodeRenderer"},
		{TypeJSON, "*preview.CodeRenderer"},
		{TypeYAML, "*preview.CodeRenderer"},
		{TypeDirectory, "*preview.DirectoryRenderer"},
		{TypeImage, "*preview.ImageRenderer"},
		{TypeBinary, "*preview.BinaryRenderer"},
		{TypePlainText, "*preview.PlainTextRenderer"},
	}

	for _, tt := range tests {
		t.Run(tt.ft.String(), func(t *testing.T) {
			renderer := GetRenderer(tt.ft)
			if renderer == nil {
				t.Fatalf("GetRenderer(%v) returned nil", tt.ft)
			}
		})
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct {
		bytes    int64
		expected string
	}{
		{0, "0 B"},
		{500, "500 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}
	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := formatSize(tt.bytes)
			if result != tt.expected {
				t.Errorf("formatSize(%d) = %s, want %s", tt.bytes, result, tt.expected)
			}
		})
	}
}

func TestRenderCached_DifferentWidths(t *testing.T) {
	ClearCache()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(path, []byte("hello world"), 0644)

	r1, err := RenderCached(path, 80)
	if err != nil {
		t.Fatal(err)
	}

	r2, err := RenderCached(path, 40)
	if err != nil {
		t.Fatal(err)
	}

	// Both should succeed even though they use different widths
	if r1 == "" || r2 == "" {
		t.Error("expected non-empty results for both widths")
	}
}
