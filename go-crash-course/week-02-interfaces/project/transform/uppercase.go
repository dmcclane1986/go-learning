package transform

import (
	"bytes"
	"io"
)

// UppercaseTransformer converts all text to uppercase.
type UppercaseTransformer struct{}

// NewUppercaseTransformer creates a new UppercaseTransformer.
func NewUppercaseTransformer() *UppercaseTransformer {
	return &UppercaseTransformer{}
}

// Transform wraps the reader to convert output to uppercase.
func (t *UppercaseTransformer) Transform(r io.Reader) io.Reader {
	return &uppercaseReader{reader: r}
}

// Name returns the transformer name.
func (t *UppercaseTransformer) Name() string {
	return "uppercase"
}

// Description returns a description of what this transformer does.
func (t *UppercaseTransformer) Description() string {
	return "Converts all text to uppercase"
}

type uppercaseReader struct {
	reader io.Reader
}

func (u *uppercaseReader) Read(p []byte) (int, error) {
	n, err := u.reader.Read(p)
	if n > 0 {
		copy(p[:n], bytes.ToUpper(p[:n]))
	}
	return n, err
}

