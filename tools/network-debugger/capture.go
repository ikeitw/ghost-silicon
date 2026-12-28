// tools/network-debugger/capture.go
// Package main — request/response capture for the network debugger.
package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// CapturedRequest holds everything recorded about one HTTP exchange.
type CapturedRequest struct {
	URL        string
	Method     string
	StatusCode int
	Status     string
	Latency    time.Duration
	Headers    http.Header
	BodyPrefix string // first 512 bytes of response body
	Error      error
}

// Capture records response metadata and reads at most 512 bytes of the body.
func Capture(client *http.Client, method, url string) *CapturedRequest {
	c := &CapturedRequest{URL: url, Method: method}

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		c.Error = fmt.Errorf("build request: %w", err)
		return c
	}

	start := time.Now()
	resp, err := client.Do(req)
	c.Latency = time.Since(start)

	if err != nil {
		c.Error = err
		return c
	}
	defer resp.Body.Close() //nolint:errcheck

	c.StatusCode = resp.StatusCode
	c.Status = resp.Status
	c.Headers = resp.Header

	prefix, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	c.BodyPrefix = string(prefix)
	if err != nil {
		c.Error = fmt.Errorf("read response: %w", err)
	}

	return c
}
