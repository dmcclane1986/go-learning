package source

import "os"

// StdinSource reads from standard input.
type StdinSource struct{}

// NewStdinSource creates a new StdinSource.
func NewStdinSource() *StdinSource {
	return &StdinSource{}
}

// Read implements io.Reader.
func (s *StdinSource) Read(p []byte) (int, error) {
	return os.Stdin.Read(p)
}

// Name returns the source name for logging.
func (s *StdinSource) Name() string {
	return "stdin"
}

