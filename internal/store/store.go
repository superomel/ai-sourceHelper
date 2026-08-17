package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/superomel/ai-sourcehelper/internal/source"
)

var (
	ErrDuplicateEntry = errors.New("source entry already exists")
	ErrEntryNotFound  = errors.New("source entry not found")
)

type SourceStore interface {
	Add(entry source.Entry) error
	List() ([]source.Entry, error)
	Get(idOrName string) (source.Entry, error)
	Remove(idOrName string) error
}

type FileStore struct {
	path string
	mu   sync.Mutex
}

type fileData struct {
	Entries []source.Entry `json:"entries"`
}

func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

func (s *FileStore) Add(entry source.Entry) error {
	if err := entry.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.load()
	if err != nil {
		return err
	}
	for _, existing := range data.Entries {
		if existing.ID == entry.ID || existing.Name == entry.Name {
			return ErrDuplicateEntry
		}
	}

	data.Entries = append(data.Entries, entry)
	sortEntries(data.Entries)
	return s.save(data)
}

func (s *FileStore) List() ([]source.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.load()
	if err != nil {
		return nil, err
	}

	entries := append([]source.Entry(nil), data.Entries...)
	sortEntries(entries)
	return entries, nil
}

func (s *FileStore) Get(idOrName string) (source.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.load()
	if err != nil {
		return source.Entry{}, err
	}

	for _, entry := range data.Entries {
		if entry.ID == idOrName || entry.Name == idOrName {
			return entry, nil
		}
	}
	return source.Entry{}, ErrEntryNotFound
}

func (s *FileStore) Remove(idOrName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.load()
	if err != nil {
		return err
	}

	next := data.Entries[:0]
	removed := false
	for _, entry := range data.Entries {
		if entry.ID == idOrName || entry.Name == idOrName {
			removed = true
			continue
		}
		next = append(next, entry)
	}
	if !removed {
		return ErrEntryNotFound
	}

	data.Entries = next
	return s.save(data)
}

func (s *FileStore) load() (fileData, error) {
	content, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return fileData{}, nil
	}
	if err != nil {
		return fileData{}, err
	}
	if len(content) == 0 {
		return fileData{}, nil
	}

	var data fileData
	if err := json.Unmarshal(content, &data); err != nil {
		return fileData{}, fmt.Errorf("read source store: %w", err)
	}
	return data, nil
}

func (s *FileStore) save(data fileData) error {
	dir := filepath.Dir(s.path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	content = append(content, '\n')

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, content, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func sortEntries(entries []source.Entry) {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Name == entries[j].Name {
			return entries[i].ID < entries[j].ID
		}
		return entries[i].Name < entries[j].Name
	})
}
