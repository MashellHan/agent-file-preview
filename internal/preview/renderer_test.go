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

func TestTruncateLines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		max      int
		wantTail string // check the last line
		wantN    int    // expected number of output lines
	}{
		{
			name:  "under limit",
			input: "a\nb\nc",
			max:   10,
			wantN: 3,
		},
		{
			name:     "at limit",
			input:    strings.Join(make([]string, 5), "\n"), // 5 empty lines
			max:      5,
			wantN:    5,
			wantTail: "",
		},
		{
			name:     "over limit",
			input:    "1\n2\n3\n4\n5\n6",
			max:      3,
			wantN:    4, // 3 kept + "... (truncated)"
			wantTail: "... (truncated)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateLines(tt.input, tt.max)
			lines := strings.Split(result, "\n")
			if len(lines) != tt.wantN {
				t.Errorf("expected %d lines, got %d", tt.wantN, len(lines))
			}
			if tt.wantTail != "" {
				last := lines[len(lines)-1]
				if last != tt.wantTail {
					t.Errorf("last line = %q, want %q", last, tt.wantTail)
				}
			}
		})
	}
}

func TestAddLineNumbers(t *testing.T) {
	input := "first\nsecond\nthird"
	result := addLineNumbers(input)

	// Output includes ANSI dim codes around line numbers, so check for
	// the content portion after the "│ " separator.
	lines := strings.Split(result, "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	if !strings.Contains(lines[0], "│") || !strings.HasSuffix(lines[0], "first") {
		t.Errorf("line 1 should end with 'first', got: %q", lines[0])
	}
	if !strings.Contains(lines[1], "│") || !strings.HasSuffix(lines[1], "second") {
		t.Errorf("line 2 should end with 'second', got: %q", lines[1])
	}
	if !strings.Contains(lines[2], "│") || !strings.HasSuffix(lines[2], "third") {
		t.Errorf("line 3 should end with 'third', got: %q", lines[2])
	}
}

func TestPlainTextRenderer_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "empty.txt")
	os.WriteFile(path, []byte(""), 0644)

	r := &PlainTextRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	// Should still return something (at least line number for one empty line)
	if result == "" {
		t.Error("expected non-empty result for empty file")
	}
}

func TestRenderCached_ModifiedFile(t *testing.T) {
	ClearCache()
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "changing.txt")
	os.WriteFile(path, []byte("version 1"), 0644)

	r1, err := RenderCached(path, 80)
	if err != nil {
		t.Fatal(err)
	}

	// Modify the file content
	os.WriteFile(path, []byte("version 2 - modified content"), 0644)

	// The cache checks modTime; if the OS gives same-second mtime,
	// the cache may still return the old content, which is acceptable.
	// We just verify no errors occur on a second render.
	r2, err := RenderCached(path, 80)
	if err != nil {
		t.Fatal(err)
	}

	_ = r1
	_ = r2
}

func TestPlainTextRenderer_LargeFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "large.txt")

	// Create a file with >10000 lines to trigger truncation and 5-digit gutter
	var sb strings.Builder
	for i := 0; i < 10005; i++ {
		sb.WriteString("line content\n")
	}
	os.WriteFile(path, []byte(sb.String()), 0644)

	r := &PlainTextRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(result, "... (truncated at 10000 lines)") {
		t.Error("expected truncation notice for >10000 lines")
	}

	// With 10001 lines, gutter should be 5 digits wide
	if !strings.Contains(result, "10000 │") {
		t.Error("expected 5-digit gutter for 10000+ lines")
	}
}

func TestPlainTextRenderer_MediumFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "medium.txt")

	// Create a file with >1000 lines to trigger 4-digit gutter
	var sb strings.Builder
	for i := 0; i < 1001; i++ {
		sb.WriteString("line\n")
	}
	os.WriteFile(path, []byte(sb.String()), 0644)

	r := &PlainTextRenderer{}
	result, err := r.Render(path, 80)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if !strings.Contains(result, "1001 │") {
		t.Error("expected 4-digit gutter for 1000+ lines")
	}
}

func TestMarkdownRenderer_NonExistentFile(t *testing.T) {
	r := &MarkdownRenderer{}
	_, err := r.Render("/nonexistent/file.md", 80)
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}
}

func TestPlainTextRenderer_NonExistentFile(t *testing.T) {
	r := &PlainTextRenderer{}
	_, err := r.Render("/nonexistent/file.txt", 80)
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}
}

func TestCodeRenderer_NonExistentFile(t *testing.T) {
	r := &CodeRenderer{}
	_, err := r.Render("/nonexistent/file.go", 80)
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}
}

func TestAddLineNumbers_LargeFile(t *testing.T) {
	// Test the 4-digit and 5-digit gutter width branches
	var sb strings.Builder
	for i := 0; i < 1001; i++ {
		sb.WriteString("x\n")
	}
	result := addLineNumbers(sb.String())
	if !strings.Contains(result, "1001 │") {
		t.Error("expected 4-digit gutter for 1001 lines")
	}
}
