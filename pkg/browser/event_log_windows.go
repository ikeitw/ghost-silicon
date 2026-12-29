package browser

import "sync"

// eventLog overwrites the oldest entry in constant time at capacity.
// next is the index of the next write, including before the first wrap.
type eventLog[T any] struct {
	mu      sync.Mutex
	entries []T
	next    int
}

func newEventLog[T any](capacity int) *eventLog[T] {
	return &eventLog[T]{entries: make([]T, 0, capacity)}
}

func (l *eventLog[T]) add(entry T) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) < cap(l.entries) {
		l.entries = append(l.entries, entry)
	} else {
		l.entries[l.next] = entry
	}
	l.next = (l.next + 1) % cap(l.entries)
}

func (l *eventLog[T]) snapshot() []T {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := len(l.entries)
	out := make([]T, n)
	for i := range out {
		out[i] = l.entries[(l.next+n-1-i)%n]
	}
	return out
}

func (l *eventLog[T]) clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	clear(l.entries)
	l.entries = l.entries[:0]
	l.next = 0
}
