package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	AppName      = "agent-file-preview"
	TrackingFile = "tracked-files.json"
	ConfigDir    = ".agent-file-preview"
)

// DataDir returns the data directory, respecting XDG_DATA_HOME if set.
func DataDir() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, AppName)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: cannot determine home directory: %v; using current directory\n", err)
		return filepath.Join(".", ConfigDir)
	}
	return filepath.Join(home, ConfigDir)
}

func TrackingPath() string {
	return filepath.Join(DataDir(), TrackingFile)
}

func EnsureDataDir() error {
	return os.MkdirAll(DataDir(), 0755)
}

// CodeTheme returns the syntax highlighting theme.
// Defaults to "monokai", overridable via AFP_THEME env var.
func CodeTheme() string {
	if theme := os.Getenv("AFP_THEME"); theme != "" {
		return theme
	}
	return "monokai"
}
