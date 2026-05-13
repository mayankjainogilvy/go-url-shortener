package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/mayankjainogilvy/go-url-shortener/internal/shortener"
	"github.com/mayankjainogilvy/go-url-shortener/internal/store"
)

type server struct {
	store store.Store
}

type shortenRequest struct {
	URL string `json:"url"`
	// TtlSeconds is optional; 0 means no expiry.
	TtlSeconds int `json:"ttl_seconds"`
}

type shortenResponse struct {
	Code string `json:"code"`
}

func (s *server) shorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "url is required", http.StatusBadRequest)
		return
	}
	code, err := shortener.GenerateCode(7)
	if err != nil {
		http.Error(w, "failed to generate code", http.StatusInternalServerError)
		return
	}
	ttl := time.Duration(req.TtlSeconds) * time.Second
	if err := s.store.Put(code, req.URL, ttl); err != nil {
		http.Error(w, "failed to store", http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(shortenResponse{Code: code})
}

func (s *server) resolve(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[len("/r/"):]
	if code == "" {
		http.Error(w, "code is required", http.StatusBadRequest)
		return
	}
	url, err := s.store.Get(code)
	if err != nil {
		if errors.Is(err, shortener.ErrNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, "lookup failed", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

func (s *server) stats(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.store.Stats())
}

func main() {
	addr := ":" + envOr("PORT", "8080")
	s := &server{store: store.NewMemoryStore()}

	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", s.shorten)
	mux.HandleFunc("/r/", s.resolve)
	mux.HandleFunc("/stats", s.stats)
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Printf("URL shortener listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
