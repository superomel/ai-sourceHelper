package config

import (
	"errors"
	"testing"
)

func TestServerConfigValidate(t *testing.T) {
	tests := []struct {
		name string
		in   ServerConfig
		want error
	}{
		{
			name: "valid",
			in:   ServerConfig{ListenAddress: "127.0.0.1:50051", StoragePath: "/tmp/source-helper.json"},
		},
		{
			name: "empty listen address",
			in:   ServerConfig{StoragePath: "/tmp/source-helper.json"},
			want: ErrEmptyListenAddress,
		},
		{
			name: "invalid listen address",
			in:   ServerConfig{ListenAddress: "localhost", StoragePath: "/tmp/source-helper.json"},
			want: nil,
		},
		{
			name: "empty storage path",
			in:   ServerConfig{ListenAddress: "127.0.0.1:50051"},
			want: ErrEmptyStoragePath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Validate()
			if tt.name == "invalid listen address" {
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

func TestClientConfigValidate(t *testing.T) {
	tests := []struct {
		name string
		in   ClientConfig
		want error
	}{
		{
			name: "valid",
			in:   ClientConfig{ServerAddress: "127.0.0.1:50051"},
		},
		{
			name: "empty server address",
			in:   ClientConfig{},
			want: ErrEmptyServerAddress,
		},
		{
			name: "invalid server address",
			in:   ClientConfig{ServerAddress: "localhost"},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Validate()
			if tt.name == "invalid server address" {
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
