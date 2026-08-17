package tui

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/superomel/ai-sourcehelper/internal/source"
)

func TestSelectorMovementAndSelection(t *testing.T) {
	selector := NewSelector(entries())

	selector.Handle("down")
	if selector.Cursor() != 1 {
		t.Fatalf("cursor = %d, want 1", selector.Cursor())
	}

	selector.Handle("j")
	if selector.Cursor() != 2 {
		t.Fatalf("cursor = %d, want 2", selector.Cursor())
	}

	selector.Handle("j")
	if selector.Cursor() != 2 {
		t.Fatalf("cursor after bottom move = %d, want 2", selector.Cursor())
	}

	selector.Handle("up")
	if selector.Cursor() != 1 {
		t.Fatalf("cursor = %d, want 1", selector.Cursor())
	}

	selector.Handle("")
	selected, ok := selector.Selected()
	if !ok {
		t.Fatal("expected selection")
	}
	if selected.ID != "home" {
		t.Fatalf("selected id = %q, want home", selected.ID)
	}
}

func TestSelectorCancel(t *testing.T) {
	selector := NewSelector(entries())

	selector.Handle("q")
	if !selector.Done() {
		t.Fatal("selector should be done")
	}
	if !selector.Canceled() {
		t.Fatal("selector should be canceled")
	}
	if _, ok := selector.Selected(); ok {
		t.Fatal("did not expect selected entry")
	}
}

func TestSelectReadsInput(t *testing.T) {
	var out bytes.Buffer

	selected, err := Select(strings.NewReader("j\n\n"), &out, entries())
	if err != nil {
		t.Fatalf("Select() error = %v", err)
	}
	if selected.ID != "home" {
		t.Fatalf("selected id = %q, want home", selected.ID)
	}
	if !strings.Contains(out.String(), "Select source entry") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestSelectCancel(t *testing.T) {
	var out bytes.Buffer

	_, err := Select(strings.NewReader("q\n"), &out, entries())
	if !errors.Is(err, ErrSelectionCanceled) {
		t.Fatalf("Select() error = %v, want %v", err, ErrSelectionCanceled)
	}
}

func entries() []source.Entry {
	return []source.Entry{
		{ID: "work", Name: "Work", Path: "/tmp/work.env"},
		{ID: "home", Name: "Home", Path: "/tmp/home.env"},
		{ID: "ops", Name: "Ops", Path: "/tmp/ops.env"},
	}
}
