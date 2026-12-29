package browser

import "testing"

func TestBlockerRequestMatching(t *testing.T) {
	b := new(Blocker)
	b.Reload("tracker.example.org\norg\n/ads/banner")
	for raw, want := range map[string]bool{
		"https://a.b.TRACKER.example.org/path": true,
		"https://tracker.example.org:443":      true,
		"https://nottracker.example.org/":      false,
		"https://example.org/ADS/banner":       true,
		"data:text/plain,/ads/banner":          false,
		"https://example.org/":                 false,
	} {
		if got := b.ShouldBlock(raw); got != want {
			t.Errorf("%s got %t", raw, got)
		}
	}
	if b.BlockedCount() != 3 {
		t.Fatal(b.BlockedCount())
	}
}

func BenchmarkRequestFilter(b *testing.B) {
	filter := NewBlocker()
	const raw = "https://media.assets.images.example.org/img/photo.webp"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		filter.shouldBlock(extractHost(raw), raw)
	}
}
