package store

import (
	"errors"
	"testing"

	"github.com/superomel/ai-sourcehelper/internal/source"
)

func TestFileStoreAddListGetRemove(t *testing.T) {
	path := t.TempDir() + "/sources.json"
	store := NewFileStore(path)

	entry := source.Entry{ID: "work", Name: "Work", Path: "/tmp/work.env"}
	if err := store.Add(entry); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	entries, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("List() len = %d, want 1", len(entries))
	}
	if entries[0] != entry {
		t.Fatalf("List()[0] = %#v, want %#v", entries[0], entry)
	}

	got, err := store.Get("Work")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != entry {
		t.Fatalf("Get() = %#v, want %#v", got, entry)
	}

	reloaded := NewFileStore(path)
	got, err = reloaded.Get("work")
	if err != nil {
		t.Fatalf("Get() after reload error = %v", err)
	}
	if got != entry {
		t.Fatalf("Get() after reload = %#v, want %#v", got, entry)
	}

	if err := reloaded.Remove("work"); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	entries, err = reloaded.List()
	if err != nil {
		t.Fatalf("List() after remove error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("List() after remove len = %d, want 0", len(entries))
	}
}

func TestFileStoreMissingFileStartsEmpty(t *testing.T) {
	store := NewFileStore(t.TempDir() + "/missing/sources.json")

	entries, err := store.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("List() len = %d, want 0", len(entries))
	}
}

func TestFileStoreDuplicateEntry(t *testing.T) {
	store := NewFileStore(t.TempDir() + "/sources.json")

	entry := source.Entry{ID: "work", Name: "Work", Path: "/tmp/work.env"}
	if err := store.Add(entry); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if err := store.Add(entry); !errors.Is(err, ErrDuplicateEntry) {
		t.Fatalf("Add() duplicate error = %v, want %v", err, ErrDuplicateEntry)
	}
}

func TestFileStoreNotFound(t *testing.T) {
	store := NewFileStore(t.TempDir() + "/sources.json")

	if _, err := store.Get("missing"); !errors.Is(err, ErrEntryNotFound) {
		t.Fatalf("Get() error = %v, want %v", err, ErrEntryNotFound)
	}
	if err := store.Remove("missing"); !errors.Is(err, ErrEntryNotFound) {
		t.Fatalf("Remove() error = %v, want %v", err, ErrEntryNotFound)
	}
}
