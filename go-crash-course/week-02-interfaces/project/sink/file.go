package sink

import (
	"fmt"
	"os"
)

// FileSink writes to a file on disk.
type FileSink struct {
	path string
	file *os.File
}

// NewFileSink creates a new FileSink for the given path.
func NewFileSink(path string) (*FileSink, error) {
	file, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("failed to create file %s: %w", path, err)
	}
	return &FileSink{
		path: path,
		file: file,
	}, nil
}

// Write implements io.Writer.
func (f *FileSink) Write(p []byte) (int, error) {
	return f.file.Write(p)
}

// Name returns the sink name for logging.
func (f *FileSink) Name() string {
	return fmt.Sprintf("file:%s", f.path)
}

// Close closes the underlying file.
func (f *FileSink) Close() error {
	return f.file.Close()
}

