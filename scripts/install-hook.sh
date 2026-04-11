#!/bin/bash
set -euo pipefail

SETTINGS="$HOME/.claude/settings.json"
BINARY="agent-file-preview"

if ! command -v "$BINARY" &>/dev/null; then
    echo "Error: $BINARY not found in PATH."
    echo "Run 'make install' first."
    exit 1
fi

if [ ! -f "$SETTINGS" ]; then
    echo "Error: $SETTINGS not found."
    echo "Is Claude Code installed?"
    exit 1
fi

# Check if hook already exists
if grep -q "agent-file-preview" "$SETTINGS" 2>/dev/null; then
    echo "Hook already installed in $SETTINGS"
    exit 0
fi

echo "Note: To add the PostToolUse hook, add this to your ~/.claude/settings.json hooks section:"
echo ""
echo '  "PostToolUse": ['
echo '    {'
echo '      "matcher": "Write",'
echo '      "hooks": [{'
echo '        "type": "command",'
echo '        "command": "agent-file-preview add \"$TOOL_INPUT_FILE_PATH\""'
echo '      }]'
echo '    }'
echo '  ]'
echo ""
echo "Or run: make hook"
