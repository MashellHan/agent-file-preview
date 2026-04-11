package tracker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/MashellHan/agent-file-preview/internal/config"
	"github.com/MashellHan/agent-file-preview/internal/preview"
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
	tmpPath := path + fmt.Sprintf(".%d.tmp", os.Getpid())

	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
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

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("acquire lock: %w", err)
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	return fn()
}

func Add(path string, source string) error {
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

		ft := preview.Detect(absPath).String()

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

