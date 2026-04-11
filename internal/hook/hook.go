package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// hookEntry represents a single hook command.
type hookEntry struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// matcherHooks represents a matcher with its hooks.
type matcherHooks struct {
	Matcher string      `json:"matcher"`
	Hooks   []hookEntry `json:"hooks"`
}

const hookCommand = `agent-file-preview add "$TOOL_INPUT_FILE_PATH"`
const hookBinary = "agent-file-preview"

// settingsPath returns the Claude Code settings.json path.
func settingsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "settings.json")
}

// IsInstalled checks if the hook is already installed.
func IsInstalled() bool {
	data, err := os.ReadFile(settingsPath())
	if err != nil {
		return false
	}
	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		return false
	}
	return containsHook(settings)
}

func containsHook(settings map[string]interface{}) bool {
	hooks, ok := settings["hooks"]
	if !ok {
		return false
	}
	data, _ := json.Marshal(hooks)
	s := string(data)
	return len(s) > 0 && contains(s, hookBinary)
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Install adds the PostToolUse hook to Claude Code settings.json.
// It creates a backup before modifying.
func Install() error {
	path := settingsPath()

	// Read existing settings
	var settings map[string]interface{}
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("read settings: %w", err)
		}
		// Create new settings if not exists
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return fmt.Errorf("create config dir: %w", err)
		}
		settings = make(map[string]interface{})
	} else {
		// Backup existing
		backupPath := path + ".backup"
		if err := os.WriteFile(backupPath, data, 0644); err != nil {
			return fmt.Errorf("backup settings: %w", err)
		}
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("parse settings: %w", err)
		}
	}

	// Check if already installed
	if containsHook(settings) {
		return fmt.Errorf("hook already installed")
	}

	// Build hook entries
	writeHook := matcherHooks{
		Matcher: "Write",
		Hooks: []hookEntry{
			{Type: "command", Command: hookCommand},
		},
	}
	editHook := matcherHooks{
		Matcher: "Edit",
		Hooks: []hookEntry{
			{Type: "command", Command: hookCommand},
		},
	}

	// Add to hooks section
	hooks, _ := settings["hooks"].(map[string]interface{})
	if hooks == nil {
		hooks = make(map[string]interface{})
	}

	// Get existing PostToolUse or create new
	var postToolUse []interface{}
	if existing, ok := hooks["PostToolUse"]; ok {
		if arr, ok := existing.([]interface{}); ok {
			postToolUse = arr
		}
	}

	// Marshal our hooks into interface{} via JSON roundtrip
	for _, h := range []matcherHooks{writeHook, editHook} {
		raw, _ := json.Marshal(h)
		var iface interface{}
		json.Unmarshal(raw, &iface)
		postToolUse = append(postToolUse, iface)
	}

	hooks["PostToolUse"] = postToolUse
	settings["hooks"] = hooks

	// Write back
	output, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	if err := os.WriteFile(path, output, 0644); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	return nil
}

// Uninstall removes the agent-file-preview hooks from settings.json.
func Uninstall() error {
	path := settingsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read settings: %w", err)
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		return fmt.Errorf("parse settings: %w", err)
	}

	hooks, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("no hooks found")
	}

	postToolUse, ok := hooks["PostToolUse"].([]interface{})
	if !ok {
		return fmt.Errorf("no PostToolUse hooks found")
	}

	// Filter out our hooks
	var filtered []interface{}
	for _, entry := range postToolUse {
		raw, _ := json.Marshal(entry)
		if !contains(string(raw), hookBinary) {
			filtered = append(filtered, entry)
		}
	}

	if len(filtered) == 0 {
		delete(hooks, "PostToolUse")
	} else {
		hooks["PostToolUse"] = filtered
	}

	if len(hooks) == 0 {
		delete(settings, "hooks")
	}

	output, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	return os.WriteFile(path, output, 0644)
}
