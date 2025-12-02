package checker

import (
	"bytes"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// ParseLinks extracts all links from HTML content.
// baseURL is used to resolve relative links.
func ParseLinks(baseURL string, body []byte) ([]string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	var links []string
	seen := make(map[string]bool)

	var extract func(*html.Node)
	extract = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					link := strings.TrimSpace(attr.Val)
					
					// Skip empty links, anchors, javascript, mailto, etc.
					if link == "" || strings.HasPrefix(link, "#") ||
						strings.HasPrefix(link, "javascript:") ||
						strings.HasPrefix(link, "mailto:") ||
						strings.HasPrefix(link, "tel:") {
						continue
					}

					parsed, err := url.Parse(link)
					if err != nil {
						continue
					}

					// Resolve relative URL
					resolved := base.ResolveReference(parsed)
					
					// Only include http/https links
					if resolved.Scheme != "http" && resolved.Scheme != "https" {
						continue
					}

					// Remove fragment
					resolved.Fragment = ""
					
					finalURL := resolved.String()
					
					// Deduplicate
					if !seen[finalURL] {
						seen[finalURL] = true
						links = append(links, finalURL)
					}
				}
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extract(c)
		}
	}
	extract(doc)

	return links, nil
}

// IsSameDomain checks if a URL is on the same domain as the base URL.
func IsSameDomain(baseURL, checkURL string) bool {
	base, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	
	check, err := url.Parse(checkURL)
	if err != nil {
		return false
	}

	return base.Host == check.Host
}

