package tui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/superomel/ai-sourcehelper/internal/source"
)

var ErrSelectionCanceled = errors.New("selection canceled")

type Selector struct {
	entries []source.Entry
	cursor  int
	done    bool
	cancel  bool
}

func NewSelector(entries []source.Entry) *Selector {
	copied := append([]source.Entry(nil), entries...)
	return &Selector{entries: copied}
}

func (s *Selector) Cursor() int {
	return s.cursor
}

func (s *Selector) Done() bool {
	return s.done
}

func (s *Selector) Canceled() bool {
	return s.cancel
}

func (s *Selector) Selected() (source.Entry, bool) {
	if len(s.entries) == 0 || s.cancel {
		return source.Entry{}, false
	}
	return s.entries[s.cursor], s.done
}

func (s *Selector) Handle(input string) {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "k", "up":
		if s.cursor > 0 {
			s.cursor--
		}
	case "j", "down":
		if s.cursor < len(s.entries)-1 {
			s.cursor++
		}
	case "", "enter":
		if len(s.entries) > 0 {
			s.done = true
		}
	case "q", "esc", "ctrl+c":
		s.cancel = true
		s.done = true
	}
}

func (s *Selector) Render(out io.Writer) {
	fmt.Fprintln(out, "Select source entry")
	fmt.Fprintln(out, "j/down: next, k/up: previous, enter: select, q: cancel")
	fmt.Fprintln(out, "")

	if len(s.entries) == 0 {
		fmt.Fprintln(out, "No source entries configured.")
		return
	}

	for i, entry := range s.entries {
		prefix := "  "
		if i == s.cursor {
			prefix = "> "
		}
		fmt.Fprintf(out, "%s%s (%s): %s\n", prefix, entry.Name, entry.ID, entry.Path)
	}
}

func Select(in io.Reader, out io.Writer, entries []source.Entry) (source.Entry, error) {
	selector := NewSelector(entries)
	if len(entries) == 0 {
		selector.Render(out)
		return source.Entry{}, ErrSelectionCanceled
	}

	reader := bufio.NewReader(in)
	for !selector.Done() {
		selector.Render(out)
		fmt.Fprint(out, "> ")

		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return source.Entry{}, err
		}
		selector.Handle(line)
		if errors.Is(err, io.EOF) && strings.TrimSpace(line) == "" && !selector.Done() {
			return source.Entry{}, ErrSelectionCanceled
		}
	}

	selected, ok := selector.Selected()
	if !ok {
		return source.Entry{}, ErrSelectionCanceled
	}
	return selected, nil
}
