package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"fileprocessor/processor"
	"fileprocessor/sink"
	"fileprocessor/source"
	"fileprocessor/transform"
)

func main() {
	inFlag := flag.String("in", "stdin", "Input source: file path, URL (http://...), or 'stdin'")
	outFlag := flag.String("out", "stdout", "Output sink: file path, 'stdout', or 'discard'")
	transformFlag := flag.String("transform", "", "Comma-separated transformers: uppercase, lowercase, linenumber, wordcount")
	describeFlag := flag.Bool("describe", false, "Describe the pipeline without running it")
	flag.Parse()

	// Create source
	src, err := createSource(*inFlag)
	if err != nil {
		log.Fatal("Source error: ", err)
	}

	// Create sink
	snk, err := createSink(*outFlag)
	if err != nil {
		log.Fatal("Sink error: ", err)
	}

	// Create processor
	proc := processor.New(src, snk)

	// Track word count transformer for stats output
	var wordCounter *transform.WordCountTransformer

	// Add transformers
	if *transformFlag != "" {
		for _, name := range strings.Split(*transformFlag, ",") {
			name = strings.TrimSpace(name)
			t := createTransformer(name)
			if t != nil {
				proc.AddTransformer(t)
				// Track word counter for stats
				if wc, ok := t.(*transform.WordCountTransformer); ok {
					wordCounter = wc
				}
			} else {
				log.Printf("Warning: unknown transformer %q ignored", name)
			}
		}
	}

	// If describe mode, just print pipeline and exit
	if *describeFlag {
		fmt.Println(proc.Describe())
		return
	}

	// Process
	if err := proc.Process(); err != nil {
		log.Fatal("Processing error: ", err)
	}

	// Print word count stats if used
	if wordCounter != nil {
		words, lines, chars := wordCounter.Count()
		fmt.Printf("\nWord count statistics:\n")
		fmt.Printf("  Lines: %d\n", lines)
		fmt.Printf("  Words: %d\n", words)
		fmt.Printf("  Characters: %d\n", chars)
	}

	// Cleanup
	if err := proc.Close(); err != nil {
		log.Fatal("Cleanup error: ", err)
	}
}

func createSource(spec string) (source.Source, error) {
	switch {
	case spec == "stdin":
		return source.NewStdinSource(), nil
	case strings.HasPrefix(spec, "http://") || strings.HasPrefix(spec, "https://"):
		return source.NewURLSource(spec)
	default:
		// Assume it's a file path
		return source.NewFileSource(spec)
	}
}

func createSink(spec string) (sink.Sink, error) {
	switch spec {
	case "stdout":
		return sink.NewStdoutSink(), nil
	case "discard":
		return sink.NewDiscardSink(), nil
	default:
		// Assume it's a file path
		return sink.NewFileSink(spec)
	}
}

func createTransformer(name string) transform.Transformer {
	switch strings.ToLower(name) {
	case "uppercase", "upper":
		return transform.NewUppercaseTransformer()
	case "lowercase", "lower":
		return transform.NewLowercaseTransformer()
	case "linenumber", "lines", "ln":
		return transform.NewLineNumberTransformer("%4d | ")
	case "wordcount", "wc":
		return transform.NewWordCountTransformer()
	default:
		return nil
	}
}

func init() {
	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "File Processor - A pluggable file processing tool\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -in file.txt -out output.txt\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -in file.txt -out stdout -transform uppercase\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -in file.txt -out stdout -transform \"linenumber,uppercase\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -in https://example.com/data.txt -out output.txt\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  echo \"hello world\" | %s -in stdin -out stdout -transform uppercase\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nAvailable transformers:\n")
		fmt.Fprintf(os.Stderr, "  uppercase, upper    - Convert text to uppercase\n")
		fmt.Fprintf(os.Stderr, "  lowercase, lower    - Convert text to lowercase\n")
		fmt.Fprintf(os.Stderr, "  linenumber, lines   - Add line numbers\n")
		fmt.Fprintf(os.Stderr, "  wordcount, wc       - Count words, lines, and characters\n")
	}
}

