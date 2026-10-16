// Package ratelimit implements an in-memory fixed-window limiter per key.
package ratelimit

import (
	"sync"
	"time"
)

const maxKeys = 100_000

type window struct {
	start time.Time
	count int
}

type Limiter struct {
	max    int
	period time.Duration
	mu     sync.Mutex
	hits   map[string]*window
}

// New returns a limiter allowing max hits per key per period; max 0 disables it.
func New(max int, period time.Duration) *Limiter {
	return &Limiter{max: max, period: period, hits: make(map[string]*window)}
}

func (l *Limiter) Allow(key string) bool {
	if l.max <= 0 {
		return true
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	w, ok := l.hits[key]
	if !ok || now.Sub(w.start) >= l.period {
		if !ok && len(l.hits) >= maxKeys {
			l.evictExpired(now)
		}
		w = &window{start: now}
		l.hits[key] = w
	}
	w.count++
	return w.count <= l.max
}

func (l *Limiter) evictExpired(now time.Time) {
	for key, w := range l.hits {
		if now.Sub(w.start) >= l.period {
			delete(l.hits, key)
		}
	}
	if len(l.hits) >= maxKeys {
		clear(l.hits)
	}
}
