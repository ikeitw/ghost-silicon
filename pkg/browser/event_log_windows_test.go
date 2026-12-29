package browser

import (
	"slices"
	"testing"
)

func TestEventLogWrapAndClear(t *testing.T) {
	l := newEventLog[int](3)
	if l.snapshot() == nil {
		t.Fatal("empty snapshot must serialize as an array")
	}
	for i := 1; i <= 8; i++ {
		l.add(i)
		want := []int{i, i - 1, i - 2}
		if got := l.snapshot(); !slices.Equal(got, want[:min(i, 3)]) {
			t.Fatalf("after %d writes: %v", i, got)
		}
	}
	old := l.snapshot()
	l.clear()
	if len(l.snapshot()) != 0 || !slices.Equal(old, []int{8, 7, 6}) {
		t.Fatal("clear corrupted the snapshot")
	}
	if !slices.Equal(l.entries[:cap(l.entries)], []int{0, 0, 0}) {
		t.Fatal("clear retained entries")
	}
	l.add(9)
	if !slices.Equal(l.snapshot(), []int{9}) {
		t.Fatal("stale entries after clear")
	}
}
