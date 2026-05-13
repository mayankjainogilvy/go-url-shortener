package store

import (
	"errors"
	"testing"

	"github.com/mayankjainogilvy/go-url-shortener/internal/shortener"
)

func TestMemoryStore_PutGet(t *testing.T) {
	s := NewMemoryStore()
	if err := s.Put("abc", "https://example.com"); err != nil {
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
