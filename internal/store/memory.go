package store

import (
	"sync"

	"github.com/mayankjainogilvy/go-url-shortener/internal/shortener"
)

// Store is the minimal interface a backing store must satisfy.
type Store interface {
	Put(code, url string) error
	Get(code string) (string, error)
}

// MemoryStore is an in-process Store implementation safe for concurrent use.
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{data: make(map[string]string)}
}

func (m *MemoryStore) Put(code, url string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[code] = url
	return nil
}

func (m *MemoryStore) Get(code string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	url, ok := m.data[code]
	if !ok {
		return "", shortener.ErrNotFound
	}
	return url, nil
}
