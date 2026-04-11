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

func TestIsInstalled_CorruptJSON(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte("{invalid"), 0644)

	if IsInstalled() {
		t.Error("Should return false for corrupt JSON")
	}
}

func TestUninstall_MissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	err := Uninstall()
	if err == nil {
		t.Error("Expected error when settings file doesn't exist")
	}
}

func TestUninstall_CorruptJSON(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte("{bad json"), 0644)

	err := Uninstall()
	if err == nil {
		t.Error("Expected error for corrupt JSON")
	}
}

func TestUninstall_NoHooksKey(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(`{"theme":"dark"}`), 0644)

	err := Uninstall()
	if err == nil {
		t.Error("Expected error when no hooks key exists")
	}
}

func TestUninstall_NoPostToolUse(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)
	settings := `{"hooks":{"PreToolUse":[]}}`
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), []byte(settings), 0644)

	err := Uninstall()
	if err == nil {
		t.Error("Expected error when no PostToolUse hooks exist")
	}
}

func TestUninstall_PreservesOtherHooks(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	// Install our hook
	Install()

	// Add another PostToolUse hook manually
	data, _ := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	var settings map[string]interface{}
	json.Unmarshal(data, &settings)

	hooks := settings["hooks"].(map[string]interface{})
	postToolUse := hooks["PostToolUse"].([]interface{})
	otherHook := map[string]interface{}{
		"matcher": "Read",
		"hooks":   []interface{}{map[string]interface{}{"type": "command", "command": "echo hello"}},
	}
	postToolUse = append(postToolUse, otherHook)
	hooks["PostToolUse"] = postToolUse
	settings["hooks"] = hooks
	output, _ := json.MarshalIndent(settings, "", "  ")
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), output, 0644)

	// Uninstall
	if err := Uninstall(); err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}

	// Verify other hook preserved
	newData, _ := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	var newSettings map[string]interface{}
	json.Unmarshal(newData, &newSettings)

	newHooks, ok := newSettings["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("hooks key should still exist")
	}
	remaining, ok := newHooks["PostToolUse"].([]interface{})
	if !ok {
		t.Fatal("PostToolUse should still exist")
	}
	if len(remaining) != 1 {
		t.Errorf("expected 1 remaining hook, got %d", len(remaining))
	}
}

func TestUninstall_RemovesEmptyHooksKey(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	// Install then uninstall
	Install()
	Uninstall()

	data, _ := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	var settings map[string]interface{}
	json.Unmarshal(data, &settings)

	if _, ok := settings["hooks"]; ok {
		t.Error("hooks key should be removed when empty")
	}
}

func TestInstall_NoSettingsDir(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Don't create .claude dir — Install should create it
	if err := Install(); err != nil {
		t.Fatalf("Install should create .claude dir: %v", err)
	}

	if !IsInstalled() {
		t.Error("Hook should be installed")
	}
}

func TestContains_EdgeCases(t *testing.T) {
	if contains("", "test") {
		t.Error("empty string should not contain 'test'")
	}
	if !contains("test", "test") {
		t.Error("'test' should contain 'test'")
	}
	if contains("tes", "test") {
		t.Error("'tes' should not contain 'test'")
	}
	if !contains("abtestcd", "test") {
		t.Error("'abtestcd' should contain 'test'")
	}
}

func TestInstall_ExistingPostToolUse(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	claudeDir := filepath.Join(tmpDir, ".claude")
	os.MkdirAll(claudeDir, 0755)

	// Write settings with existing PostToolUse hooks
	existing := map[string]interface{}{
		"hooks": map[string]interface{}{
			"PostToolUse": []interface{}{
				map[string]interface{}{
					"matcher": "Read",
					"hooks":   []interface{}{map[string]interface{}{"type": "command", "command": "echo read"}},
				},
			},
		},
	}
	data, _ := json.MarshalIndent(existing, "", "  ")
	os.WriteFile(filepath.Join(claudeDir, "settings.json"), data, 0644)

	if err := Install(); err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// Verify existing PostToolUse hook preserved + ours added
	newData, _ := os.ReadFile(filepath.Join(claudeDir, "settings.json"))
	var settings map[string]interface{}
	json.Unmarshal(newData, &settings)

	hooks := settings["hooks"].(map[string]interface{})
	postToolUse := hooks["PostToolUse"].([]interface{})

	// Should have: 1 existing + 2 ours (Write + Edit)
	if len(postToolUse) != 3 {
		t.Errorf("expected 3 PostToolUse hooks, got %d", len(postToolUse))
	}
}
