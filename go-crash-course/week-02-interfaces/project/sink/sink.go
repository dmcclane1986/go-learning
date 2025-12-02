// Package sink provides data sink interfaces and implementations.
package sink

import "io"

// Sink represents any data destination that can be written to.
type Sink interface {
	io.Writer
	Name() string
}

// Closer is an optional interface for sinks that need cleanup.
type Closer interface {
	Close() error
}

// CloseIfNeeded closes the sink if it implements Closer.
func CloseIfNeeded(s Sink) error {
	if closer, ok := s.(Closer); ok {
		return closer.Close()
	}
	return nil
}

