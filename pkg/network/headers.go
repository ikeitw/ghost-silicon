// pkg/network/headers.go
// Package network — header policy.
// Enforces which HTTP headers are sent on every outbound request.
// Headers are applied after the request is cloned so the original is unchanged.
package network

import (
	"net/http"
	"strconv"
	"strings"
)

// HeaderPolicy defines headers to add, override, or remove on each request.
type HeaderPolicy struct {
	// Set maps header names to values that are unconditionally applied.
	Set map[string]string

	// Remove is the list of header names to strip before sending.
	Remove []string

	// SetIfMissing maps header names to values applied only when the header
	// is not already present in the request.
	SetIfMissing map[string]string
}

// DefaultHeaderPolicy returns a minimal safe default that does not alter
// the headers the renderer sets — only strips internal ghost-silicon headers.
func DefaultHeaderPolicy() *HeaderPolicy {
	return &HeaderPolicy{
		Remove: []string{
			"X-GS-Session-ID", // internal ghost-silicon metadata must not leak
			"X-GS-Profile-ID",
		},
	}
}

// ProfileHeaderPolicy sets Accept-Language when the request omits it.
func ProfileHeaderPolicy(languages []string, _ string) *HeaderPolicy {
	p := DefaultHeaderPolicy()
	if len(languages) > 0 {
		p.SetIfMissing = map[string]string{
			"Accept-Language": buildAcceptLanguage(languages),
		}
	}
	return p
}

// Apply mutates req in place by enforcing the header policy.
func (p *HeaderPolicy) Apply(req *http.Request) {
	for _, name := range p.Remove {
		req.Header.Del(name)
	}
	for name, value := range p.Set {
		req.Header.Set(name, value)
	}
	for name, value := range p.SetIfMissing {
		if req.Header.Get(name) == "" {
			req.Header.Set(name, value)
		}
	}
}

// buildAcceptLanguage converts ["en-US","en"] to "en-US,en;q=0.9".
func buildAcceptLanguage(langs []string) string {
	if len(langs) == 0 {
		return "en-US,en;q=0.9"
	}
	parts := make([]string, len(langs))
	parts[0] = langs[0]
	for i := 1; i < len(langs); i++ {
		parts[i] = langs[i] + ";q=0." + strconv.Itoa(max(1, 10-i))
	}
	return strings.Join(parts, ",")
}
