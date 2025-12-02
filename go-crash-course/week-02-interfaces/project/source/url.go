package source

import (
	"fmt"
	"io"
	"net/http"
)

// URLSource reads from an HTTP URL.
type URLSource struct {
	url  string
	body io.ReadCloser
}

// NewURLSource creates a new URLSource for the given URL.
func NewURLSource(url string) (*URLSource, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL %s: %w", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("URL %s returned status %d", url, resp.StatusCode)
	}
	return &URLSource{
		url:  url,
		body: resp.Body,
	}, nil
}

// Read implements io.Reader.
func (u *URLSource) Read(p []byte) (int, error) {
	return u.body.Read(p)
}

// Name returns the source name for logging.
func (u *URLSource) Name() string {
	return fmt.Sprintf("url:%s", u.url)
}

// Close closes the HTTP response body.
func (u *URLSource) Close() error {
	return u.body.Close()
}

