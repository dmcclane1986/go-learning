// Package processor coordinates reading from sources, transforming, and writing to sinks.
package processor

import (
	"fmt"
	"io"

	"fileprocessor/sink"
	"fileprocessor/source"
	"fileprocessor/transform"
)

// Processor coordinates data flow from source through transformers to sink.
type Processor struct {
	source       source.Source
	sink         sink.Sink
	transformers []transform.Transformer
}

// New creates a new Processor with the given source and sink.
func New(src source.Source, snk sink.Sink) *Processor {
	return &Processor{
		source:       src,
		sink:         snk,
		transformers: make([]transform.Transformer, 0),
	}
}

// AddTransformer adds a transformer to the processing pipeline.
// Returns the Processor for method chaining.
func (p *Processor) AddTransformer(t transform.Transformer) *Processor {
	p.transformers = append(p.transformers, t)
	return p
}

// Process reads from source, applies transformers, and writes to sink.
func (p *Processor) Process() error {
	// Start with the source as our reader
	var reader io.Reader = p.source

	// Apply each transformer
	for _, t := range p.transformers {
		reader = t.Transform(reader)
	}

	// Copy from transformed reader to sink
	n, err := io.Copy(p.sink, reader)
	if err != nil {
		return fmt.Errorf("processing failed: %w", err)
	}

	fmt.Printf("Processed %d bytes from %s to %s\n", n, p.source.Name(), p.sink.Name())
	return nil
}

// Close closes both source and sink if they implement Closer.
func (p *Processor) Close() error {
	var errs []error

	if err := source.CloseIfNeeded(p.source); err != nil {
		errs = append(errs, fmt.Errorf("failed to close source: %w", err))
	}

	if err := sink.CloseIfNeeded(p.sink); err != nil {
		errs = append(errs, fmt.Errorf("failed to close sink: %w", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("close errors: %v", errs)
	}
	return nil
}

// Describe returns a description of the processing pipeline.
func (p *Processor) Describe() string {
	desc := fmt.Sprintf("Pipeline:\n  Source: %s\n  Sink: %s\n", p.source.Name(), p.sink.Name())

	if len(p.transformers) > 0 {
		desc += "  Transformers:\n"
		for i, t := range p.transformers {
			desc += fmt.Sprintf("    %d. %s\n", i+1, transform.GetDescription(t))
		}
	} else {
		desc += "  Transformers: none\n"
	}

	return desc
}

