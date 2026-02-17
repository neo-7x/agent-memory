// Package store provides the core storage abstraction for agent-memory.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Fact represents a structured key-value memory entry.
type Fact struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Store manages facts persisted as a JSON file.
type Store struct {
	mu    sync.RWMutex
	path  string
	facts map[string]*Fact
}

// New creates or loads a Store from the given directory.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create dir: %w", err)
	}
	s := &Store{
		path:  filepath.Join(dir, "facts.json"),
		facts: make(map[string]*Fact),
	}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load: %w", err)
	}
	return s, nil
}

// Add creates or updates a fact.
func (s *Store) Add(key, value string, tags []string) *Fact {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	if f, ok := s.facts[key]; ok {
		f.Value = value
		f.Tags = tags
		f.UpdatedAt = now
		return f
	}
	f := &Fact{
		Key:       key,
		Value:     value,
		Tags:      tags,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.facts[key] = f
	return f
}

// Get retrieves a fact by key.
func (s *Store) Get(key string) (*Fact, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.facts[key]
	return f, ok
}

// Delete removes a fact by key. Returns true if it existed.
func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.facts[key]
	if ok {
		delete(s.facts, key)
	}
	return ok
}

// List returns all facts, optionally filtered by tag.
func (s *Store) List(tag string) []*Fact {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var out []*Fact
	for _, f := range s.facts {
		if tag != "" && !hasTag(f.Tags, tag) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// Search returns facts whose key or value contain the query (case-insensitive).
func (s *Store) Search(query string) []*Fact {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(query)
	var out []*Fact
	for _, f := range s.facts {
		if strings.Contains(strings.ToLower(f.Key), q) ||
			strings.Contains(strings.ToLower(f.Value), q) {
			out = append(out, f)
		}
	}
	return out
}

// Save persists facts to disk.
func (s *Store) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := json.MarshalIndent(s.facts, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Count returns the number of stored facts.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.facts)
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.facts)
}

func hasTag(tags []string, tag string) bool {
	for _, t := range tags {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}
