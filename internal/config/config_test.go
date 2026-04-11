package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDataDir_Default(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")

	dir := DataDir()
	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ConfigDir)
	if dir != expected {
		t.Errorf("DataDir() = %s, want %s", dir, expected)
	}
}

func TestDataDir_XDG(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdg)

	dir := DataDir()
	expected := filepath.Join(xdg, AppName)
	if dir != expected {
		t.Errorf("DataDir() = %s, want %s", dir, expected)
	}
}

func TestTrackingPath(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")

	path := TrackingPath()
	if !strings.HasSuffix(path, TrackingFile) {
		t.Errorf("TrackingPath() = %s, should end with %s", path, TrackingFile)
	}
}

func TestEnsureDataDir(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpDir)

	err := EnsureDataDir()
	if err != nil {
		t.Fatalf("EnsureDataDir() error = %v", err)
	}

	expected := filepath.Join(tmpDir, AppName)
	info, err := os.Stat(expected)
	if err != nil {
		t.Fatalf("expected dir %s to exist: %v", expected, err)
	}
	if !info.IsDir() {
		t.Errorf("expected %s to be directory", expected)
	}
}

func TestCodeTheme_Default(t *testing.T) {
	t.Setenv("AFP_THEME", "")
	theme := CodeTheme()
	if theme != "monokai" {
		t.Errorf("CodeTheme() = %s, want monokai", theme)
	}
}

func TestCodeTheme_Custom(t *testing.T) {
	t.Setenv("AFP_THEME", "dracula")
	theme := CodeTheme()
	if theme != "dracula" {
		t.Errorf("CodeTheme() = %s, want dracula", theme)
	}
}

func TestAppNameConstant(t *testing.T) {
	if AppName != "agent-file-preview" {
		t.Errorf("AppName = %s, want agent-file-preview", AppName)
	}
}
