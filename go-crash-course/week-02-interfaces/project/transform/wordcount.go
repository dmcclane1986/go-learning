package transform

import (
	"bufio"
	"io"
	"sync"
	"unicode"
)

// WordCountTransformer counts words, lines, and characters.
// It passes data through unchanged but records statistics.
type WordCountTransformer struct {
	words int
	lines int
	chars int
	mu    sync.Mutex
}

// NewWordCountTransformer creates a new WordCountTransformer.
func NewWordCountTransformer() *WordCountTransformer {
	return &WordCountTransformer{}
}

// Transform wraps the reader to count statistics while passing data through.
func (t *WordCountTransformer) Transform(r io.Reader) io.Reader {
	pr, pw := io.Pipe()

	go func() {
		defer pw.Close()

		scanner := bufio.NewScanner(r)
		scanner.Split(bufio.ScanLines)

		for scanner.Scan() {
			line := scanner.Text()

			t.mu.Lock()
			t.lines++
			t.chars += len(line) + 1 // +1 for newline
			t.words += countWords(line)
			t.mu.Unlock()

			pw.Write([]byte(line + "\n"))
		}

		if err := scanner.Err(); err != nil {
			pw.CloseWithError(err)
		}
	}()

	return pr
}

// Name returns the transformer name.
func (t *WordCountTransformer) Name() string {
	return "wordcount"
}

// Description returns a description of what this transformer does.
func (t *WordCountTransformer) Description() string {
	return "Counts words, lines, and characters while passing data through"
}

// Count returns the current word, line, and character counts.
func (t *WordCountTransformer) Count() (words, lines, chars int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.words, t.lines, t.chars
}

// Reset resets all counters to zero.
func (t *WordCountTransformer) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.words = 0
	t.lines = 0
	t.chars = 0
}

func countWords(s string) int {
	count := 0
	inWord := false

	for _, r := range s {
		if unicode.IsSpace(r) {
			inWord = false
		} else if !inWord {
			inWord = true
			count++
		}
	}

	return count
}

