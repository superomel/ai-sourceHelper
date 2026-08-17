package config

import (
	"errors"
	"fmt"
	"net"
	"strings"
)

const (
	DefaultListenAddress = "127.0.0.1:50051"
	DefaultServerAddress = "127.0.0.1:50051"
	DefaultStoragePath   = "source-helper.sources.json"
)

var (
	ErrEmptyListenAddress = errors.New("server listen address is required")
	ErrEmptyStoragePath   = errors.New("server storage path is required")
	ErrEmptyServerAddress = errors.New("client server address is required")
)

type ServerConfig struct {
	ListenAddress string `json:"listen_address"`
	StoragePath   string `json:"storage_path"`
}

type ClientConfig struct {
	ServerAddress string `json:"server_address"`
}

func DefaultServerConfigValue() ServerConfig {
	return ServerConfig{
		ListenAddress: DefaultListenAddress,
		StoragePath:   DefaultStoragePath,
	}
}

func DefaultClientConfigValue() ClientConfig {
	return ClientConfig{ServerAddress: DefaultServerAddress}
}

func (c ServerConfig) Validate() error {
	if strings.TrimSpace(c.ListenAddress) == "" {
		return ErrEmptyListenAddress
	}
	if _, _, err := net.SplitHostPort(c.ListenAddress); err != nil {
		return fmt.Errorf("invalid server listen address: %w", err)
	}
	if strings.TrimSpace(c.StoragePath) == "" {
		return ErrEmptyStoragePath
	}
	if strings.ContainsRune(c.StoragePath, '\x00') {
		return fmt.Errorf("server storage path contains NUL byte")
	}
	return nil
}

func (c ClientConfig) Validate() error {
	if strings.TrimSpace(c.ServerAddress) == "" {
		return ErrEmptyServerAddress
	}
	if _, _, err := net.SplitHostPort(c.ServerAddress); err != nil {
		return fmt.Errorf("invalid client server address: %w", err)
	}
	return nil
}
