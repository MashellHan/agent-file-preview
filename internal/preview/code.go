package preview

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/MashellHan/agent-file-preview/internal/config"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

const maxCodeLines = 10000

type CodeRenderer struct{}

func (r *CodeRenderer) Render(path string, width int) (string, error) {
	data, truncated, err := readFileLimited(path)
	if err != nil {
		return "", err
	}

	content := string(data)
	filename := filepath.Base(path)

	// Truncate source before highlighting to avoid splitting ANSI sequences
	content = truncateLines(content, maxCodeLines)

	lexer := lexers.Match(filename)
	if lexer == nil {
		lexer = lexers.Analyse(content)
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	lexer = chroma.Coalesce(lexer)

	style := styles.Get(config.CodeTheme())
	formatter := formatters.Get("terminal256")

	iterator, err := lexer.Tokenise(nil, content)
	if err != nil {
		return addLineNumbers(content), nil
	}

	var buf bytes.Buffer
	if err := formatter.Format(&buf, style, iterator); err != nil {
		return addLineNumbers(content), nil
	}

	result := addLineNumbers(buf.String())

	if truncated {
		result += "\n\n... (file truncated at 10MB)"
	}

	return result, nil
}

func truncateLines(s string, maxLines int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines = append(lines, "... (truncated)")
	}
	return strings.Join(lines, "\n")
}

func addLineNumbers(s string) string {
	lines := strings.Split(s, "\n")
	totalLines := len(lines)

	gutterWidth := 3
	switch {
	case totalLines >= 10000:
		gutterWidth = 5
	case totalLines >= 1000:
		gutterWidth = 4
	}

	format := fmt.Sprintf("%%%dd \u2502 ", gutterWidth)
	dimStart := "\033[38;5;243m"
	dimEnd := "\033[0m"

	var sb strings.Builder
	for i, line := range lines {
		sb.WriteString(dimStart)
		sb.WriteString(fmt.Sprintf(format, i+1))
		sb.WriteString(dimEnd)
		sb.WriteString(line)
		if i < len(lines)-1 {
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}
