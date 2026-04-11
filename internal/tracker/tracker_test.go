package tracker

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MashellHan/agent-file-preview/internal/preview"
)

func TestAdd_NewFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	testFile := filepath.Join(tmpDir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Hello"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := Add(testFile, "manual", "markdown"); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	files, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Path != testFile {
		t.Errorf("expected path %s, got %s", testFile, files[0].Path)
	}
	if files[0].FileType != "markdown" {
		t.Errorf("expected file type markdown, got %s", files[0].FileType)
	}
	if files[0].Source != "manual" {
		t.Errorf("expected source manual, got %s", files[0].Source)
	}
}

func TestAdd_Duplicate(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	testFile := filepath.Join(tmpDir, "test.go")
	if err := os.WriteFile(testFile, []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := Add(testFile, "manual", "code"); err != nil {
		t.Fatal(err)
	}
	if err := Add(testFile, "hook", "code"); err != nil {
		t.Fatal(err)
	}

	files, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file (dedup), got %d", len(files))
	}
}

func TestAdd_ResolvesAbsolutePath(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	testFile := filepath.Join(tmpDir, "rel.txt")
	if err := os.WriteFile(testFile, []byte("text"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := Add(testFile, "manual", "plaintext"); err != nil {
		t.Fatal(err)
	}

	files, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatal("expected 1 file")
	}
	if !filepath.IsAbs(files[0].Path) {
		t.Errorf("expected absolute path, got %s", files[0].Path)
	}
}

func TestClear(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	testFile := filepath.Join(tmpDir, "test.md")
	if err := os.WriteFile(testFile, []byte("# Hello"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := Add(testFile, "manual", "markdown"); err != nil {
		t.Fatal(err)
	}
	if err := Clear(); err != nil {
		t.Fatal(err)
	}

	files, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("expected 0 files after clear, got %d", len(files))
	}
}

func TestRemove(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	f1 := filepath.Join(tmpDir, "a.md")
	f2 := filepath.Join(tmpDir, "b.go")
	os.WriteFile(f1, []byte("# A"), 0644)
	os.WriteFile(f2, []byte("package b"), 0644)

	Add(f1, "manual", "markdown")
	Add(f2, "manual", "code")

	if err := Remove(f1); err != nil {
		t.Fatal(err)
	}

	files, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Path != f2 {
		t.Errorf("expected %s, got %s", f2, files[0].Path)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	files, err := Load()
	if err != nil {
		t.Fatalf("expected no error for missing file, got %v", err)
	}
	if files != nil {
		t.Fatalf("expected nil files, got %v", files)
	}
}

func TestDetectFileType(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{"markdown", "readme.md", "markdown"},
		{"go code", "main.go", "code"},
		{"python", "script.py", "code"},
		{"json", "config.json", "json"},
		{"yaml", "docker-compose.yml", "yaml"},
		{"image", "photo.png", "image"},
		{"plain text", "notes.txt", "plaintext"},
		{"unknown extension", "data.xyz", "plaintext"},
	}

	tmpDir := t.TempDir()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tmpDir, tt.path)
			os.WriteFile(path, []byte("content"), 0644)
			result := preview.Detect(path).String()
			if result != tt.expected {
				t.Errorf("Detect(%s) = %s, want %s", tt.path, result, tt.expected)
			}
		})
	}
}

func TestDetectFileType_Directory(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "subdir")
	os.Mkdir(subDir, 0755)

	result := preview.Detect(subDir).String()
	if result != "directory" {
		t.Errorf("expected directory, got %s", result)
	}
}

func TestLoad_CorruptJSON(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Ensure data dir exists and write corrupt JSON
	dataDir := filepath.Join(tmpDir, ".agent-file-preview")
	os.MkdirAll(dataDir, 0755)
	os.WriteFile(filepath.Join(dataDir, "tracked-files.json"), []byte("{invalid json"), 0644)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for corrupt JSON")
	}
}

func TestLoad_UnreadableFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	dataDir := filepath.Join(tmpDir, ".agent-file-preview")
	os.MkdirAll(dataDir, 0755)

	trackingPath := filepath.Join(dataDir, "tracked-files.json")
	os.WriteFile(trackingPath, []byte(`{"version":"1.0","files":[]}`), 0644)

	// Make file unreadable
	os.Chmod(trackingPath, 0000)
	defer os.Chmod(trackingPath, 0644)

	_, err := Load()
	if err == nil {
		t.Fatal("expected error for unreadable file")
	}
}

func TestAdd_EmptyFileType(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("hello"), 0644)

	if err := Add(testFile, "manual", ""); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	files, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatal("expected 1 file")
	}
	if files[0].FileType != "unknown" {
		t.Errorf("expected 'unknown' for empty file type, got %s", files[0].FileType)
	}
}

func TestAdd_NonExistentFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	nonExistent := filepath.Join(tmpDir, "does-not-exist.txt")
	if err := Add(nonExistent, "manual", "plaintext"); err != nil {
		t.Fatalf("Add should succeed even for non-existent file: %v", err)
	}

	files, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatal("expected 1 file")
	}
	// Size should be 0 since file doesn't exist
	if files[0].Size != 0 {
		t.Errorf("expected size 0 for non-existent file, got %d", files[0].Size)
	}
}

func TestRemove_NonExistentEntry(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Remove a file that was never added
	err := Remove(filepath.Join(tmpDir, "not-tracked.txt"))
	if err != nil {
		t.Fatalf("Remove should not error for non-tracked file: %v", err)
	}
}

func TestSave_ReadOnlyDataDir(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Create data dir and make it read-only to cause WriteFile failure
	dataDir := filepath.Join(tmpDir, ".agent-file-preview")
	os.MkdirAll(dataDir, 0755)

	// First add a file successfully
	testFile := filepath.Join(tmpDir, "test.txt")
	os.WriteFile(testFile, []byte("hello"), 0644)
	Add(testFile, "manual", "plaintext")

	// Make data dir read-only
	os.Chmod(dataDir, 0555)
	defer os.Chmod(dataDir, 0755)

	// Try to add another file — save should fail on WriteFile
	testFile2 := filepath.Join(tmpDir, "test2.txt")
	os.WriteFile(testFile2, []byte("world"), 0644)
	err := Add(testFile2, "manual", "plaintext")
	if err == nil {
		t.Fatal("expected error when data dir is read-only")
	}
}

func TestWithLock_BadDataDir(t *testing.T) {
	tmpDir := t.TempDir()
	// Set HOME to a location where we can't create dirs
	readOnlyDir := filepath.Join(tmpDir, "readonly")
	os.MkdirAll(readOnlyDir, 0755)
	os.Chmod(readOnlyDir, 0555)
	defer os.Chmod(readOnlyDir, 0755)

	t.Setenv("HOME", filepath.Join(readOnlyDir, "nonexistent"))

	err := Clear()
	if err == nil {
		t.Fatal("expected error when data dir cannot be created")
	}
}
