package transform

import (
	"io"
	"strings"
)

// ChainTransformer applies multiple transformers in sequence.
type ChainTransformer struct {
	transformers []Transformer
}

// NewChain creates a new ChainTransformer with the given transformers.
func NewChain(transformers ...Transformer) *ChainTransformer {
	return &ChainTransformer{
		transformers: transformers,
	}
}

// Add appends a transformer to the chain.
func (c *ChainTransformer) Add(t Transformer) *ChainTransformer {
	c.transformers = append(c.transformers, t)
	return c
}

// Transform applies all transformers in sequence.
func (c *ChainTransformer) Transform(r io.Reader) io.Reader {
	result := r
	for _, t := range c.transformers {
		result = t.Transform(result)
	}
	return result
}

// Name returns the transformer name.
func (c *ChainTransformer) Name() string {
	if len(c.transformers) == 0 {
		return "chain(empty)"
	}

	names := make([]string, len(c.transformers))
	for i, t := range c.transformers {
		names[i] = t.Name()
	}
	return "chain(" + strings.Join(names, " -> ") + ")"
}

// Description returns a description of all transformers in the chain.
func (c *ChainTransformer) Description() string {
	if len(c.transformers) == 0 {
		return "Empty chain (no transformations)"
	}

	var sb strings.Builder
	sb.WriteString("Chain of transformations:\n")
	for i, t := range c.transformers {
		sb.WriteString("  ")
		sb.WriteString(strings.Repeat(" ", i))
		sb.WriteString("-> ")
		sb.WriteString(GetDescription(t))
		sb.WriteString("\n")
	}
	return sb.String()
}

// Transformers returns the list of transformers in the chain.
func (c *ChainTransformer) Transformers() []Transformer {
	return c.transformers
}

