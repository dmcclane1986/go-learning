package source

import (
	"fmt"
	"os"
)

// FileSource reads from a file on disk.
type FileSource struct {
	path string
	file *os.File
}

// NewFileSource creates a new FileSource for the given path.
func NewFileSource(path string) (*FileSource, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", path, err)
	}
	return &FileSource{
		path: path,
		file: file,
	}, nil
}

// Read implements io.Reader.
func (f *FileSource) Read(p []byte) (int, error) {
	return f.file.Read(p)
}

// Name returns the source name for logging.
func (f *FileSource) Name() string {
	return fmt.Sprintf("file:%s", f.path)
}

// Close closes the underlying file.
func (f *FileSource) Close() error {
	return f.file.Close()
}

