package store

import (
	"errors"
	"testing"
	"time"

	"github.com/mayankjainogilvy/go-url-shortener/internal/shortener"
)

func TestMemoryStore_PutGet(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Put("abc", "https://example.com", 0); err != nil {
		t.Fatalf("Put: %v", err)
	}
	got, err := s.Get("abc")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != "https://example.com" {
		t.Errorf("got %q", got)
	}
}

func TestMemoryStore_GetMissingReturnsNotFound(t *testing.T) {
	s := NewMemoryStore()
	_, err := s.Get("nope")
	if !errors.Is(err, shortener.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryStore_TTLExpiry(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Put("temp", "https://example.com", 10*time.Millisecond); err != nil {
		t.Fatalf("Put: %v", err)
	}
	time.Sleep(20 * time.Millisecond)
	if _, err := s.Get("temp"); !errors.Is(err, shortener.ErrNotFound) {
		t.Errorf("expected ErrNotFound after expiry, got %v", err)
	}
}

func TestMemoryStore_Stats(t *testing.T) {
	s := NewMemoryStore()
	_ = s.Put("a", "https://a.example", 0)
	_, _ = s.Get("a")
	_, _ = s.Get("a")
	_, _ = s.Get("missing")

	stats := s.Stats()
	if stats.Hits != 2 || stats.Misses != 1 || stats.Live != 1 {
		t.Errorf("unexpected stats: %+v", stats)
	}
}
