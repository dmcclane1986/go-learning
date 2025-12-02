package sink

import "os"

// StdoutSink writes to standard output.
type StdoutSink struct{}

// NewStdoutSink creates a new StdoutSink.
func NewStdoutSink() *StdoutSink {
	return &StdoutSink{}
}

// Write implements io.Writer.
func (s *StdoutSink) Write(p []byte) (int, error) {
	return os.Stdout.Write(p)
}

// Name returns the sink name for logging.
func (s *StdoutSink) Name() string {
	return "stdout"
}

