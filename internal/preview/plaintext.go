package preview

import (
	"fmt"
	"os"
	"strings"
)

type PlainTextRenderer struct{}

func (r *PlainTextRenderer) Render(path string, width int) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) > 10000 {
		lines = lines[:10000]
		lines = append(lines, "... (truncated)")
	}

	var sb strings.Builder
	for i, line := range lines {
		fmt.Fprintf(&sb, "%4d │ %s\n", i+1, line)
	}
	return sb.String(), nil
}
