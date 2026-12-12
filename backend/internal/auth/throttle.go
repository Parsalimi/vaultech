package auth

import (
	"sync"
	"time"
)

type throttleEntry struct {
	Count     int
	WindowEnd time.Time
}

type Throttler struct {
	mu      sync.Mutex
	entries map[string]throttleEntry
}

func NewThrottler() *Throttler { return &Throttler{entries: make(map[string]throttleEntry)} }

func (t *Throttler) Allow(key string, now time.Time, limit int, window time.Duration) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry := t.entries[key]
	if entry.WindowEnd.IsZero() || !now.Before(entry.WindowEnd) {
		entry = throttleEntry{WindowEnd: now.Add(window)}
	}
	if entry.Count >= limit {
		t.entries[key] = entry
		return false
	}
	entry.Count++
	t.entries[key] = entry
	return true
}

func (t *Throttler) Reset(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, key)
}
