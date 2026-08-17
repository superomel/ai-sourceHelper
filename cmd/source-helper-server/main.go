package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/superomel/ai-sourcehelper/internal/config"
	"github.com/superomel/ai-sourcehelper/internal/server"
	"github.com/superomel/ai-sourcehelper/internal/store"
)

func main() {
	cfg, err := loadConfig(os.Args[1:])
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sourceStore := store.NewFileStore(cfg.StoragePath)
	if err := server.Run(ctx, cfg, sourceStore, log.Default()); err != nil && ctx.Err() == nil {
		log.Fatalf("run server: %v", err)
	}
}

func loadConfig(args []string) (config.ServerConfig, error) {
	defaults := config.DefaultServerConfigValue()
	fs := flag.NewFlagSet("source-helper-server", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	listen := fs.String("listen", defaults.ListenAddress, "TCP listen address")
	storage := fs.String("storage", defaults.StoragePath, "source entry storage file")
	if err := fs.Parse(args); err != nil {
		return config.ServerConfig{}, err
	}

	cfg := config.ServerConfig{
		ListenAddress: *listen,
		StoragePath:   *storage,
	}
	if err := cfg.Validate(); err != nil {
		return config.ServerConfig{}, err
	}
	return cfg, nil
}
