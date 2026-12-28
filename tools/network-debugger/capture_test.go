package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCaptureBodyPrefix(t *testing.T) {
	for _, body := range []string{"", "short", strings.Repeat("a", 512) + "trailing bytes"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, body)
		}))
		got := Capture(server.Client(), http.MethodGet, server.URL)
		server.Close()
		if got.Error != nil {
			t.Fatal(got.Error)
		}
		if got.StatusCode != http.StatusCreated || got.BodyPrefix != body[:min(len(body), 512)] {
			t.Errorf("status %d, prefix length %d for %d bytes", got.StatusCode, len(got.BodyPrefix), len(body))
		}
	}
}
