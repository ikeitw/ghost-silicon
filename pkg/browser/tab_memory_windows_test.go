package browser

import (
	"testing"
	"time"
)

func TestMemoryGraceUsesLiveViews(t *testing.T) {
	for _, n := range []int{1, 23, 24, 100} {
		delay := memoryGrace(n)
		if n < 24 && delay != 5*time.Second || n >= 24 && delay != 1500*time.Millisecond {
			t.Fatalf("%d live views: unexpected delay %v", n, delay)
		}
	}
}
