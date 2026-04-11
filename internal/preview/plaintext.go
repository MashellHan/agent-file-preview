package preview

import (
	"fmt"
	"strings"
)

type PlainTextRenderer struct{}

func (r *PlainTextRenderer) Render(path string, width int) (string, error) {
	data, truncated, err := readFileLimited(path)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) > 10000 {
		lines = lines[:10000]
		lines = append(lines, "... (truncated at 10000 lines)")
	}

	gutterWidth := 3
	switch {
	case len(lines) >= 10000:
		gutterWidth = 5
	case len(lines) >= 1000:
		gutterWidth = 4
	}
	format := fmt.Sprintf("%%%dd │ %%s\n", gutterWidth)

	var sb strings.Builder
	for i, line := range lines {
		fmt.Fprintf(&sb, format, i+1, line)
	}
	if truncated {
		sb.WriteString("\n... (file truncated at 10MB)")
	}
	return sb.String(), nil
}
