package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	sourcev1 "github.com/superomel/ai-sourcehelper/internal/api/sourcehelper/v1"
	"github.com/superomel/ai-sourcehelper/internal/config"
	"github.com/superomel/ai-sourcehelper/internal/store"
	"google.golang.org/grpc"
)

type Logger interface {
	Printf(format string, args ...any)
}

func Run(ctx context.Context, cfg config.ServerConfig, sourceStore store.SourceStore, logger Logger) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if sourceStore == nil {
		return errors.New("source store is required")
	}

	listener, err := net.Listen("tcp", cfg.ListenAddress)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.ListenAddress, err)
	}
	defer listener.Close()

	grpcServer := NewGRPCServer(sourceStore)
	if logger != nil {
		logger.Printf("source-helper server listening on %s", listener.Addr().String())
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- grpcServer.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		stopGracefully(grpcServer)
		return ctx.Err()
	case err := <-errCh:
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return err
	}
}

func NewGRPCServer(sourceStore store.SourceStore, opts ...grpc.ServerOption) *grpc.Server {
	grpcServer := grpc.NewServer(opts...)
	sourcev1.RegisterSourceServiceServer(grpcServer, NewSourceService(sourceStore))
	return grpcServer
}

func stopGracefully(grpcServer *grpc.Server) {
	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		grpcServer.Stop()
	}
}
