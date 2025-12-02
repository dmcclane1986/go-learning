package transform

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
)

// LineNumberTransformer adds line numbers to each line.
type LineNumberTransformer struct {
	format string
}

// NewLineNumberTransformer creates a new LineNumberTransformer.
// format is used with fmt.Sprintf, e.g., "%4d | " for "   1 | ".
func NewLineNumberTransformer(format string) *LineNumberTransformer {
	if format == "" {
		format = "%d: "
	}
	return &LineNumberTransformer{format: format}
}

// Transform wraps the reader to add line numbers.
func (t *LineNumberTransformer) Transform(r io.Reader) io.Reader {
	pr, pw := io.Pipe()

	go func() {
		defer pw.Close()
		scanner := bufio.NewScanner(r)
		lineNum := 1

		for scanner.Scan() {
			prefix := fmt.Sprintf(t.format, lineNum)
			line := scanner.Bytes()

			var buf bytes.Buffer
			buf.WriteString(prefix)
			buf.Write(line)
			buf.WriteByte('\n')

			pw.Write(buf.Bytes())
			lineNum++
		}

		if err := scanner.Err(); err != nil {
			pw.CloseWithError(err)
		}
	}()

	return pr
}

// Name returns the transformer name.
func (t *LineNumberTransformer) Name() string {
	return "linenumber"
}

// Description returns a description of what this transformer does.
func (t *LineNumberTransformer) Description() string {
	return fmt.Sprintf("Adds line numbers with format %q", t.format)
}

