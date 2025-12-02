// Package source provides data source interfaces and implementations.
package source

import "io"

// Source represents any data source that can be read from.
type Source interface {
	io.Reader
	Name() string
}

// Closer is an optional interface for sources that need cleanup.
type Closer interface {
	Close() error
}

// CloseIfNeeded closes the source if it implements Closer.
func CloseIfNeeded(s Source) error {
	if closer, ok := s.(Closer); ok {
		return closer.Close()
	}
	return nil
}

