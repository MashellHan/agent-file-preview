package preview

import (
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const maxBinaryRead = 8192

type BinaryRenderer struct{}

func (r *BinaryRenderer) Render(path string, width int) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxBinaryRead))
	if err != nil {
		return "", err
	}

	mime := http.DetectContentType(data)

	var sb strings.Builder
	fmt.Fprintf(&sb, "Binary file: %s\n", path)
	fmt.Fprintf(&sb, "Size:        %s\n", formatSize(info.Size()))
	fmt.Fprintf(&sb, "MIME:        %s\n", mime)
	fmt.Fprintf(&sb, "\nHex dump (first 256 bytes):\n\n")

	preview := data
	if len(preview) > 256 {
		preview = preview[:256]
	}
	sb.WriteString(hex.Dump(preview))

	return sb.String(), nil
}
