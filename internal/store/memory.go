package store

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/mayankjainogilvy/go-url-shortener/internal/shortener"
)

// Store is the minimal interface a backing store must satisfy. A zero ttl
// means "no expiry".
type Store interface {
	Put(code, url string, ttl time.Duration) error
	Get(code string) (string, error)
	Stats() Stats
}

// Stats describes runtime counters for the store.
type Stats struct {
	Hits   uint64 `json:"hits"`
	Misses uint64 `json:"misses"`
	Live   int    `json:"live"`
}

type entry struct {
	url       string
	expiresAt time.Time // zero means never
}

// MemoryStore is an in-process Store implementation safe for concurrent use.
// Expired entries are evicted lazily on Get.
type MemoryStore struct {
	mu     sync.RWMutex
	data   map[string]entry
	hits   atomic.Uint64
	misses atomic.Uint64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]entry)}
}

func (m *MemoryStore) Put(code, url string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}
	m.data[code] = entry{url: url, expiresAt: expiresAt}
	return nil
}

func (m *MemoryStore) Get(code string) (string, error) {
	m.mu.RLock()
	e, ok := m.data[code]
	m.mu.RUnlock()
	if !ok {
		m.misses.Add(1)
		return "", shortener.ErrNotFound
	}
	if !e.expiresAt.IsZero() && time.Now().After(e.expiresAt) {
		m.mu.Lock()
		delete(m.data, code)
		m.mu.Unlock()
		m.misses.Add(1)
		return "", shortener.ErrNotFound
	}
	m.hits.Add(1)
	return e.url, nil
}

func (m *MemoryStore) Stats() Stats {
	m.mu.RLock()
	live := len(m.data)
	m.mu.RUnlock()
	return Stats{
		Hits:   m.hits.Load(),
		Misses: m.misses.Load(),
		Live:   live,
	}
}
