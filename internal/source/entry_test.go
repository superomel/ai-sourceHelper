package source

import (
	"errors"
	"testing"
)

func TestEntryValidate(t *testing.T) {
	tests := []struct {
		name string
		in   Entry
		want error
	}{
		{
			name: "valid",
			in:   Entry{ID: "default", Name: "Default", Path: "/tmp/default.env"},
		},
		{
			name: "missing id",
			in:   Entry{Name: "Default", Path: "/tmp/default.env"},
			want: ErrEmptyID,
		},
		{
			name: "missing name",
			in:   Entry{ID: "default", Path: "/tmp/default.env"},
			want: ErrEmptyName,
		},
		{
			name: "missing path",
			in:   Entry{ID: "default", Name: "Default"},
			want: ErrEmptyPath,
		},
		{
			name: "nul path",
			in:   Entry{ID: "default", Name: "Default", Path: "/tmp/a\x00b.env"},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Validate()
			if tt.name == "nul path" {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if !errors.Is(err, tt.want) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.want)
			}
		})
	}
}
