package ui

import (
	"bytes"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// previewMaxBytes keeps previews of large files cheap.
const previewMaxBytes = 64 << 10

// readPreview returns the start of a local text file, or a short note when the
// file is binary or unreadable.
func readPreview(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return "(not in the workspace)"
	}
	defer f.Close()
	buf, err := io.ReadAll(io.LimitReader(f, previewMaxBytes))
	if err != nil {
		return "(unreadable: " + err.Error() + ")"
	}
	if bytes.IndexByte(buf, 0) >= 0 || !utf8.Valid(trimPartialRune(buf)) {
		return "(binary file)"
	}
	text := string(buf)
	if len(buf) == previewMaxBytes {
		text = strings.TrimRight(text, "\n") + "\n…"
	}
	return text
}

// trimPartialRune drops a UTF-8 sequence cut off by the read limit.
func trimPartialRune(b []byte) []byte {
	for i := 0; i < utf8.UTFMax && i < len(b); i++ {
		if utf8.Valid(b[:len(b)-i]) {
			return b[:len(b)-i]
		}
	}
	return b
}
