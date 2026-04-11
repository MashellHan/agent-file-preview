package config

import (
	"os"
	"path/filepath"
)

const (
	AppName      = "agent-file-preview"
	TrackingFile = "tracked-files.json"
	ConfigDir    = ".agent-file-preview"
)

func DataDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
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
