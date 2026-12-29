package browser

import (
	"testing"
	"time"
)

func TestMemoryGraceUsesLiveViews(t *testing.T) {
	for _, n := range []int{1, 23, 24, 100} {
		if memoryGrace(n, time.Second) != 5*time.Second {
			t.Fatal("trimmed a fresh navigation too early")
		}
		delay := memoryGrace(n, 10*time.Second)
		if n < 24 && delay != 5*time.Second || n >= 24 && delay != 1500*time.Millisecond {
			t.Fatalf("%d live views: unexpected delay %v", n, delay)
		}
	}
}
