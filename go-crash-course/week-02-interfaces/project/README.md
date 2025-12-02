# Week 2 Project: Pluggable File Processor

## Overview

Build a file processor that can read from multiple sources, transform data, and output to multiple destinations. This project demonstrates the power of interfaces for creating flexible, extensible software.

## Features

1. **Multiple Input Sources**: Files, stdin, URLs, strings
2. **Multiple Output Destinations**: Files, stdout, HTTP endpoints
3. **Pluggable Transformers**: Uppercase, line numbers, word count, etc.
4. **Chainable Processing**: Combine multiple transformers

## Project Structure

```
project/
├── go.mod
├── main.go
├── source/
│   ├── source.go      # Source interface
│   ├── file.go        # File source
│   ├── stdin.go       # Stdin source
│   ├── url.go         # HTTP URL source
│   └── string.go      # String source
├── sink/
│   ├── sink.go        # Sink interface
│   ├── file.go        # File sink
│   ├── stdout.go      # Stdout sink
│   └── discard.go     # Discard sink
├── transform/
│   ├── transformer.go # Transformer interface
│   ├── uppercase.go   # Convert to uppercase
│   ├── lowercase.go   # Convert to lowercase
│   ├── linenumber.go  # Add line numbers
│   ├── wordcount.go   # Count words
│   └── chain.go       # Chain transformers
└── processor/
    └── processor.go   # Main processor logic
```

## Interface Definitions

### Source Interface

```go
// source/source.go
package source

import "io"

// Source represents any data source
type Source interface {
    io.Reader
    Name() string  // For logging/display
}

// Optional interface for sources that need cleanup
type Closer interface {
    Close() error
}
```

### Sink Interface

```go
// sink/sink.go
package sink

import "io"

// Sink represents any data destination
type Sink interface {
    io.Writer
    Name() string
}

// Optional interface for sinks that need cleanup
type Closer interface {
    Close() error
}
```

### Transformer Interface

```go
// transform/transformer.go
package transform

import "io"

// Transformer modifies data as it passes through
type Transformer interface {
    // Transform wraps a reader with transformation logic
    Transform(r io.Reader) io.Reader
    Name() string
}

// Describer is optional - describes what the transformer does
type Describer interface {
    Description() string
}
```

## Implementation Requirements

### Sources to Implement

#### FileSource
```go
type FileSource struct {
    path string
    file *os.File
}

func NewFileSource(path string) (*FileSource, error)
func (f *FileSource) Read(p []byte) (int, error)
func (f *FileSource) Name() string
func (f *FileSource) Close() error
```

#### StdinSource
```go
type StdinSource struct{}

func NewStdinSource() *StdinSource
func (s *StdinSource) Read(p []byte) (int, error)
func (s *StdinSource) Name() string
```

#### URLSource
```go
type URLSource struct {
    url  string
    body io.ReadCloser
}

func NewURLSource(url string) (*URLSource, error)
func (u *URLSource) Read(p []byte) (int, error)
func (u *URLSource) Name() string
func (u *URLSource) Close() error
```

#### StringSource
```go
type StringSource struct {
    reader *strings.Reader
    name   string
}

func NewStringSource(data, name string) *StringSource
func (s *StringSource) Read(p []byte) (int, error)
func (s *StringSource) Name() string
```

### Sinks to Implement

#### FileSink
```go
type FileSink struct {
    path string
    file *os.File
}

func NewFileSink(path string) (*FileSink, error)
func (f *FileSink) Write(p []byte) (int, error)
func (f *FileSink) Name() string
func (f *FileSink) Close() error
```

#### StdoutSink
```go
type StdoutSink struct{}

func NewStdoutSink() *StdoutSink
func (s *StdoutSink) Write(p []byte) (int, error)
func (s *StdoutSink) Name() string
```

#### DiscardSink
```go
// Useful for benchmarking or when you only care about transformer side effects
type DiscardSink struct {
    bytesWritten int64
}

func NewDiscardSink() *DiscardSink
func (d *DiscardSink) Write(p []byte) (int, error)
func (d *DiscardSink) Name() string
func (d *DiscardSink) BytesWritten() int64
```

### Transformers to Implement

#### UppercaseTransformer
```go
type UppercaseTransformer struct{}

func (t UppercaseTransformer) Transform(r io.Reader) io.Reader
func (t UppercaseTransformer) Name() string
func (t UppercaseTransformer) Description() string
```

#### LineNumberTransformer
```go
type LineNumberTransformer struct {
    format string  // e.g., "%4d | "
}

func NewLineNumberTransformer(format string) *LineNumberTransformer
func (t *LineNumberTransformer) Transform(r io.Reader) io.Reader
func (t *LineNumberTransformer) Name() string
```

#### WordCountTransformer
```go
// Doesn't transform content, but counts words
// After processing, call Count() to get results
type WordCountTransformer struct {
    words int
    lines int
    chars int
}

func (t *WordCountTransformer) Transform(r io.Reader) io.Reader
func (t *WordCountTransformer) Name() string
func (t *WordCountTransformer) Count() (words, lines, chars int)
```

#### ChainTransformer
```go
type ChainTransformer struct {
    transformers []Transformer
}

func NewChain(transformers ...Transformer) *ChainTransformer
func (c *ChainTransformer) Transform(r io.Reader) io.Reader
func (c *ChainTransformer) Name() string
```

### Processor

```go
// processor/processor.go
package processor

import (
    "fileprocessor/source"
    "fileprocessor/sink"
    "fileprocessor/transform"
)

type Processor struct {
    source       source.Source
    sink         sink.Sink
    transformers []transform.Transformer
}

func New(src source.Source, snk sink.Sink) *Processor
func (p *Processor) AddTransformer(t transform.Transformer) *Processor
func (p *Processor) Process() error
func (p *Processor) Close() error
```

## CLI Interface

```bash
# Basic usage
fileproc -in file.txt -out output.txt

# With transformers
fileproc -in file.txt -out output.txt -transform uppercase
fileproc -in file.txt -out output.txt -transform "linenumber,uppercase"

# From URL to stdout
fileproc -in https://example.com/data.txt -out stdout -transform uppercase

# From stdin to file
cat somefile.txt | fileproc -in stdin -out processed.txt

# Word count (output to discard, just count)
fileproc -in largefile.txt -out discard -transform wordcount
```

## Example main.go

```go
package main

import (
    "flag"
    "fmt"
    "log"
    "strings"

    "fileprocessor/processor"
    "fileprocessor/sink"
    "fileprocessor/source"
    "fileprocessor/transform"
)

func main() {
    inFlag := flag.String("in", "stdin", "Input source (file path, URL, or 'stdin')")
    outFlag := flag.String("out", "stdout", "Output sink (file path or 'stdout')")
    transformFlag := flag.String("transform", "", "Comma-separated transformers")
    flag.Parse()

    // Create source
    src, err := createSource(*inFlag)
    if err != nil {
        log.Fatal("Source error:", err)
    }

    // Create sink
    snk, err := createSink(*outFlag)
    if err != nil {
        log.Fatal("Sink error:", err)
    }

    // Create processor
    proc := processor.New(src, snk)

    // Add transformers
    if *transformFlag != "" {
        for _, name := range strings.Split(*transformFlag, ",") {
            t := createTransformer(strings.TrimSpace(name))
            if t != nil {
                proc.AddTransformer(t)
            }
        }
    }

    // Process
    if err := proc.Process(); err != nil {
        log.Fatal("Processing error:", err)
    }

    // Cleanup
    if err := proc.Close(); err != nil {
        log.Fatal("Cleanup error:", err)
    }

    fmt.Println("Done!")
}

func createSource(spec string) (source.Source, error) {
    // Implement based on spec
}

func createSink(spec string) (sink.Sink, error) {
    // Implement based on spec
}

func createTransformer(name string) transform.Transformer {
    // Implement based on name
}
```

## Stretch Goals

1. **Progress Reporting**: Add a transformer that reports progress
2. **Compression**: Add gzip/zlib transformers
3. **Encryption**: Add simple encryption transformer
4. **Parallel Processing**: Process multiple files concurrently
5. **Custom Transformer DSL**: Parse simple transformation rules from string

## Testing

Create tests that demonstrate interface flexibility:

```go
func TestProcessorWithDifferentSources(t *testing.T) {
    testData := "hello world"
    
    sources := []source.Source{
        source.NewStringSource(testData, "test"),
        // Can add more sources here
    }
    
    for _, src := range sources {
        var buf bytes.Buffer
        snk := /* sink that writes to buf */
        
        proc := processor.New(src, snk)
        proc.Process()
        
        if buf.String() != testData {
            t.Errorf("Source %s: expected %q, got %q", src.Name(), testData, buf.String())
        }
    }
}
```

## Submission Checklist

- [ ] All interfaces defined in their respective packages
- [ ] At least 3 source implementations
- [ ] At least 2 sink implementations
- [ ] At least 3 transformer implementations
- [ ] ChainTransformer working correctly
- [ ] Processor coordinates everything
- [ ] CLI parses arguments and runs processor
- [ ] Code handles errors gracefully
- [ ] Resources are properly closed
- [ ] Code is formatted with `go fmt`

## Learning Outcomes

By completing this project, you've demonstrated:

1. **Interface Design**: Creating clean, focused interfaces
2. **Implicit Satisfaction**: Types satisfy interfaces automatically
3. **Composition**: Combining simple interfaces for complex behavior
4. **io.Reader/Writer**: Using Go's fundamental I/O interfaces
5. **Dependency Injection**: Processor accepts any Source/Sink/Transformer
6. **Extensibility**: New sources/sinks/transformers can be added without changing existing code

You're ready for Week 3: Concurrency!

