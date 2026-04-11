package hook

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInstall_NewSettings(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	if err := Install(); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// Verify settings
	data, err := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	if err != nil {
		t.Fatalf("Read settings failed: %v", err)
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("Parse settings failed: %v", err)
	}

	if !containsHook(settings) {
		t.Error("Hook not found in settings")
	}
}

func TestInstall_ExistingSettings(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	// Write existing settings
	existing := map[string]interface{}{
		"theme": "dark",
	}
	data, _ := json.MarshalIndent(existing, "", "  ")
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), data, 0644)

	if err := Install(); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// Verify existing content preserved
	newData, _ := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	var settings map[string]interface{}
	json.Unmarshal(newData, &settings)

	if settings["theme"] != "dark" {
		t.Error("Existing settings lost")
	}
	if !containsHook(settings) {
		t.Error("Hook not found")
	}
}

func TestInstall_AlreadyInstalled(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	// Install once
	Install()

	// Second install should error
	err := Install()
	if err == nil {
		t.Error("Expected error for duplicate install")
	}
}

func TestInstall_CreatesBackup(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	settingsFile := filepath.Join(claudeDir, "settings.json")
	os.WriteFile(settingsFile, []byte(`{"original": true}`), 0644)

	Install()

	backupFile := settingsFile + ".backup"
	data, err := os.ReadFile(backupFile)
	if err != nil {
		t.Fatalf("Backup not created: %v", err)
	}
	if string(data) != `{"original": true}` {
		t.Error("Backup content mismatch")
	}
}

func TestUninstall(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	Install()
	if err := Uninstall(); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	var settings map[string]interface{}
	json.Unmarshal(data, &settings)

	if containsHook(settings) {
		t.Error("Hook still present after uninstall")
	}
}

func TestIsInstalled(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	if IsInstalled() {
		t.Error("Should not be installed initially")
	}

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)
	Install()

	if !IsInstalled() {
		t.Error("Should be installed after Install()")
	}
}
