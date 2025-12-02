// Package transform provides data transformation interfaces and implementations.
package transform

import "io"

// Transformer modifies data as it passes through.
type Transformer interface {
	// Transform wraps a reader with transformation logic.
	Transform(r io.Reader) io.Reader
	Name() string
}

// Describer is an optional interface for transformers that can describe themselves.
type Describer interface {
	Description() string
}

// GetDescription returns the description if the transformer implements Describer,
// otherwise returns the transformer name.
func GetDescription(t Transformer) string {
	if d, ok := t.(Describer); ok {
		return d.Description()
	}
	return t.Name()
}

