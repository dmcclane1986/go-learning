package transform

import (
	"bytes"
	"io"
)

// LowercaseTransformer converts all text to lowercase.
type LowercaseTransformer struct{}

// NewLowercaseTransformer creates a new LowercaseTransformer.
func NewLowercaseTransformer() *LowercaseTransformer {
	return &LowercaseTransformer{}
}

// Transform wraps the reader to convert output to lowercase.
func (t *LowercaseTransformer) Transform(r io.Reader) io.Reader {
	return &lowercaseReader{reader: r}
}

// Name returns the transformer name.
func (t *LowercaseTransformer) Name() string {
	return "lowercase"
}

// Description returns a description of what this transformer does.
func (t *LowercaseTransformer) Description() string {
	return "Converts all text to lowercase"
}

type lowercaseReader struct {
	reader io.Reader
}

func (l *lowercaseReader) Read(p []byte) (int, error) {
	n, err := l.reader.Read(p)
	if n > 0 {
		copy(p[:n], bytes.ToLower(p[:n]))
	}
	return n, err
}

