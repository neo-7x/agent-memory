package store

import (
	"os"
	"path/filepath"
	"testing"
)

func tempStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func TestAddGet(t *testing.T) {
	s := tempStore(t)
	s.Add("user.name", "Jeff", nil)
	f, ok := s.Get("user.name")
	if !ok || f.Value != "Jeff" {
		t.Fatalf("expected Jeff, got %v", f)
	}
}

func TestUpdate(t *testing.T) {
	s := tempStore(t)
	s.Add("user.tz", "UTC+8", nil)
	s.Add("user.tz", "UTC+9", nil)
	f, _ := s.Get("user.tz")
	if f.Value != "UTC+9" {
		t.Fatalf("expected UTC+9, got %s", f.Value)
	}
	if s.Count() != 1 {
		t.Fatalf("expected 1 fact, got %d", s.Count())
	}
}

func TestDelete(t *testing.T) {
	s := tempStore(t)
	s.Add("temp", "val", nil)
	if !s.Delete("temp") {
		t.Fatal("delete returned false")
	}
	if _, ok := s.Get("temp"); ok {
		t.Fatal("fact still exists after delete")
	}
	if s.Delete("nonexistent") {
		t.Fatal("delete nonexistent returned true")
	}
}

func TestListByTag(t *testing.T) {
	s := tempStore(t)
	s.Add("server.ip", "192.168.1.1", []string{"infra"})
	s.Add("user.name", "Jeff", []string{"user"})
	s.Add("server.port", "8080", []string{"infra"})

	infra := s.List("infra")
	if len(infra) != 2 {
		t.Fatalf("expected 2 infra facts, got %d", len(infra))
	}
	all := s.List("")
	if len(all) != 3 {
		t.Fatalf("expected 3 total facts, got %d", len(all))
	}
}

func TestSearch(t *testing.T) {
	s := tempStore(t)
	s.Add("user.name", "Jeff", nil)
	s.Add("user.email", "jeff@example.com", nil)
	s.Add("server.ip", "10.0.0.1", nil)

	results := s.Search("jeff")
	if len(results) != 2 {
		t.Fatalf("expected 2 results for 'jeff', got %d", len(results))
	}
	results = s.Search("server")
	if len(results) != 1 {
		t.Fatalf("expected 1 result for 'server', got %d", len(results))
	}
}

func TestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	s.Add("key1", "val1", []string{"tag1"})
	s.Add("key2", "val2", nil)
	if err := s.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(filepath.Join(dir, "facts.json")); err != nil {
		t.Fatalf("facts.json not found: %v", err)
	}

	// Reload
	s2, err := New(dir)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if s2.Count() != 2 {
		t.Fatalf("expected 2 facts after reload, got %d", s2.Count())
	}
	f, ok := s2.Get("key1")
	if !ok || f.Value != "val1" {
		t.Fatalf("expected val1, got %v", f)
	}
}
