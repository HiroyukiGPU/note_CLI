package store_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/miyaderahiroyuki/note/store"
)

func TestMarshalUnmarshal(t *testing.T) {
	note := &store.Note{
		Title:   "test-note",
		Tags:    []string{"go", "cli"},
		Created: time.Date(2026, 5, 19, 0, 0, 0, 0, time.UTC),
		Updated: time.Date(2026, 5, 19, 0, 0, 0, 0, time.UTC),
		Body:    "# Hello\n\nWorld",
	}

	raw, err := store.Marshal(note)
	if err != nil {
		t.Fatal(err)
	}

	got, err := store.Unmarshal(raw)
	if err != nil {
		t.Fatal(err)
	}

	if got.Title != note.Title {
		t.Errorf("Title: got %q, want %q", got.Title, note.Title)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "go" {
		t.Errorf("Tags: got %v, want %v", got.Tags, note.Tags)
	}
	if got.Body != note.Body {
		t.Errorf("Body: got %q, want %q", got.Body, note.Body)
	}
}

func TestFileStore_CreateAndGet(t *testing.T) {
	dir := t.TempDir()
	s := store.NewFileStore(dir, filepath.Join(dir, ".archive"))

	note, err := s.Create("my-note")
	if err != nil {
		t.Fatal(err)
	}
	if note.Title != "my-note" {
		t.Errorf("Title: got %q, want %q", note.Title, "my-note")
	}

	got, err := s.Get("my-note")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "my-note" {
		t.Errorf("Title: got %q, want %q", got.Title, "my-note")
	}
}

func TestFileStore_GetNotFound(t *testing.T) {
	dir := t.TempDir()
	s := store.NewFileStore(dir, filepath.Join(dir, ".archive"))

	_, err := s.Get("nonexistent")
	if !os.IsNotExist(err) {
		t.Errorf("expected not-found error, got: %v", err)
	}
}
