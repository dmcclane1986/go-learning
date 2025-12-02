package source

import (
	"fmt"
	"strings"
)

// StringSource reads from an in-memory string.
type StringSource struct {
	reader *strings.Reader
	name   string
}

// NewStringSource creates a new StringSource with the given data.
func NewStringSource(data, name string) *StringSource {
	return &StringSource{
		reader: strings.NewReader(data),
		name:   name,
	}
}

// Read implements io.Reader.
func (s *StringSource) Read(p []byte) (int, error) {
	return s.reader.Read(p)
}

// Name returns the source name for logging.
func (s *StringSource) Name() string {
	if s.name != "" {
		return fmt.Sprintf("string:%s", s.name)
	}
	return "string"
}
