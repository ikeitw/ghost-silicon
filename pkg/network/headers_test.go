package network

import "testing"

func TestBuildAcceptLanguage(t *testing.T) {
	langs := []string{"en-US", "en", "de", "fr", "it", "nl", "es", "el", "pt", "da", "sv"}
	want := "en-US,en;q=0.9,de;q=0.8,fr;q=0.7,it;q=0.6,nl;q=0.5,es;q=0.4,el;q=0.3,pt;q=0.2,da;q=0.1,sv;q=0.1"
	if got := buildAcceptLanguage(langs); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
