package preview

import (
	"fmt"
	"os"
	"strings"
)

type ImageRenderer struct{}

func (r *ImageRenderer) Render(path string, width int) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Image: %s\n", path)
	fmt.Fprintf(&sb, "Size:  %s\n", formatSize(info.Size()))
	fmt.Fprintf(&sb, "\n(Image preview not available in terminal — press 'o' to open)\n")

	return sb.String(), nil
}
