package source

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrEmptyID   = errors.New("source entry id is required")
	ErrEmptyName = errors.New("source entry name is required")
	ErrEmptyPath = errors.New("source entry path is required")
)

type Entry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

func (e Entry) Validate() error {
	if strings.TrimSpace(e.ID) == "" {
		return ErrEmptyID
	}
	if strings.TrimSpace(e.Name) == "" {
		return ErrEmptyName
	}
	if strings.TrimSpace(e.Path) == "" {
		return ErrEmptyPath
	}
	if strings.ContainsRune(e.Path, '\x00') {
		return fmt.Errorf("source entry path contains NUL byte")
	}
	return nil
}
