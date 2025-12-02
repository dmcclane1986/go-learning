// Package history provides calculation history tracking.
package history

import "time"

// Entry represents a single calculation in the history.
type Entry struct {
	Expression string
	Result     float64
	Timestamp  time.Time
}

// History stores a list of calculation entries.
type History struct {
	entries []Entry
}

// New creates a new History instance.
func New() *History {
	return &History{
		entries: make([]Entry, 0),
	}
}

// Add records a new calculation in the history.
func (h *History) Add(expression string, result float64) {
	entry := Entry{
		Expression: expression,
		Result:     result,
		Timestamp:  time.Now(),
	}
	h.entries = append(h.entries, entry)
}

// GetAll returns all entries in the history.
func (h *History) GetAll() []Entry {
	// Return a copy to prevent external modification
	result := make([]Entry, len(h.entries))
	copy(result, h.entries)
	return result
}

// GetLast returns the last n entries in the history.
// If n is greater than the number of entries, returns all entries.
func (h *History) GetLast(n int) []Entry {
	if n <= 0 {
		return []Entry{}
	}
	if n >= len(h.entries) {
		return h.GetAll()
	}
	start := len(h.entries) - n
	result := make([]Entry, n)
	copy(result, h.entries[start:])
	return result
}

// Clear removes all entries from the history.
func (h *History) Clear() {
	h.entries = make([]Entry, 0)
}

// Count returns the number of entries in the history.
func (h *History) Count() int {
	return len(h.entries)
}

