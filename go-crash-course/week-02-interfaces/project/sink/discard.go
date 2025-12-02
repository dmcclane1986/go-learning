package sink

import "sync/atomic"

// DiscardSink discards all data but counts bytes.
// Useful for benchmarking or when only transformer side effects matter.
type DiscardSink struct {
	bytesWritten int64
}

// NewDiscardSink creates a new DiscardSink.
func NewDiscardSink() *DiscardSink {
	return &DiscardSink{}
}

// Write implements io.Writer, discarding data but counting bytes.
func (d *DiscardSink) Write(p []byte) (int, error) {
	atomic.AddInt64(&d.bytesWritten, int64(len(p)))
	return len(p), nil
}

// Name returns the sink name for logging.
func (d *DiscardSink) Name() string {
	return "discard"
}

// BytesWritten returns the total number of bytes written.
func (d *DiscardSink) BytesWritten() int64 {
	return atomic.LoadInt64(&d.bytesWritten)
}

