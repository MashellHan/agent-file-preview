package tracker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/MashellHan/agent-file-preview/internal/config"
)

type TrackedFile struct {
	Path     string `json:"path"`
	AddedAt  string `json:"added_at"`
	FileType string `json:"file_type"`
	Size     int64  `json:"size"`
	Source   string `json:"source"`
}

type TrackingFile struct {
	Version string        `json:"version"`
	Files   []TrackedFile `json:"files"`
}

func Load() ([]TrackedFile, error) {
	path := config.TrackingPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read tracking file: %w", err)
	}

	var tf TrackingFile
	if err := json.Unmarshal(data, &tf); err != nil {
		return nil, fmt.Errorf("parse tracking file: %w", err)
	}
	return tf.Files, nil
}

func save(files []TrackedFile) error {
	if err := config.EnsureDataDir(); err != nil {
		return fmt.Errorf("ensure data dir: %w", err)
	}

	tf := TrackingFile{
		Version: "1.0",
		Files:   files,
	}
	data, err := json.MarshalIndent(tf, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal tracking file: %w", err)
	}

	path := config.TrackingPath()
	dir := filepath.Dir(path)

	tmpFile, err := os.CreateTemp(dir, "tracked-files.*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("rename temp file: %w", err)
	}
	return nil
}

func withLock(fn func() error) error {
	if err := config.EnsureDataDir(); err != nil {
		return err
	}

	lockPath := filepath.Join(config.DataDir(), ".lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("open lock file: %w", err)
	}
	defer f.Close()

	if err := lockFile(f); err != nil {
		return fmt.Errorf("acquire lock: %w", err)
	}
	defer unlockFile(f)

	return fn()
}

func Add(path string, source string, fileType string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	return withLock(func() error {
		files, err := Load()
		if err != nil {
			return err
		}

		for _, f := range files {
			if f.Path == absPath {
				return nil // already tracked
			}
		}

		var size int64
		info, err := os.Stat(absPath)
		if err == nil {
			size = info.Size()
		}

		ft := fileType
		if ft == "" {
			ft = "unknown"
		}

		files = append(files, TrackedFile{
			Path:     absPath,
			AddedAt:  time.Now().Format(time.RFC3339),
			FileType: ft,
			Size:     size,
			Source:   source,
		})

		return save(files)
	})
}

func Remove(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	return withLock(func() error {
		files, err := Load()
		if err != nil {
			return err
		}

		var filtered []TrackedFile
		for _, f := range files {
			if f.Path != absPath {
				filtered = append(filtered, f)
			}
		}

		return save(filtered)
	})
}

func Clear() error {
	return withLock(func() error {
		return save(nil)
	})
}
