package server

import (
	"context"
	"errors"
	"net"
	"testing"

	sourcev1 "github.com/superomel/ai-sourcehelper/internal/api/sourcehelper/v1"
	"github.com/superomel/ai-sourcehelper/internal/config"
	"github.com/superomel/ai-sourcehelper/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

func TestSourceServiceManagesEntries(t *testing.T) {
	service := NewSourceService(store.NewFileStore(t.TempDir() + "/sources.json"))
	ctx := context.Background()

	entry := &sourcev1.SourceEntry{
		Id:   "work",
		Name: "Work",
		Path: "/tmp/work.env",
	}
	added, err := service.AddSource(ctx, &sourcev1.AddSourceRequest{Entry: entry})
	if err != nil {
		t.Fatalf("AddSource() error = %v", err)
	}
	if added.GetEntry().GetId() != "work" {
		t.Fatalf("AddSource() id = %q, want work", added.GetEntry().GetId())
	}

	listed, err := service.ListSources(ctx, &sourcev1.ListSourcesRequest{})
	if err != nil {
		t.Fatalf("ListSources() error = %v", err)
	}
	if len(listed.GetEntries()) != 1 {
		t.Fatalf("ListSources() len = %d, want 1", len(listed.GetEntries()))
	}

	got, err := service.GetSource(ctx, &sourcev1.GetSourceRequest{IdOrName: "Work"})
	if err != nil {
		t.Fatalf("GetSource() error = %v", err)
	}
	if got.GetEntry().GetPath() != "/tmp/work.env" {
		t.Fatalf("GetSource() path = %q, want /tmp/work.env", got.GetEntry().GetPath())
	}

	if _, err := service.RemoveSource(ctx, &sourcev1.RemoveSourceRequest{IdOrName: "work"}); err != nil {
		t.Fatalf("RemoveSource() error = %v", err)
	}
}

func TestSourceServiceReturnsUsefulStatusCodes(t *testing.T) {
	service := NewSourceService(store.NewFileStore(t.TempDir() + "/sources.json"))
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
		code codes.Code
	}{
		{
			name: "missing add entry",
			call: func() error {
				_, err := service.AddSource(ctx, &sourcev1.AddSourceRequest{})
				return err
			},
			code: codes.InvalidArgument,
		},
		{
			name: "invalid add entry",
			call: func() error {
				_, err := service.AddSource(ctx, &sourcev1.AddSourceRequest{
					Entry: &sourcev1.SourceEntry{Name: "Work", Path: "/tmp/work.env"},
				})
				return err
			},
			code: codes.InvalidArgument,
		},
		{
			name: "missing get selector",
			call: func() error {
				_, err := service.GetSource(ctx, &sourcev1.GetSourceRequest{})
				return err
			},
			code: codes.InvalidArgument,
		},
		{
			name: "not found",
			call: func() error {
				_, err := service.GetSource(ctx, &sourcev1.GetSourceRequest{IdOrName: "missing"})
				return err
			},
			code: codes.NotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil {
				t.Fatal("expected error")
			}
			if got := status.Code(err); got != tt.code {
				t.Fatalf("status.Code() = %v, want %v", got, tt.code)
			}
		})
	}
}

func TestGRPCServerExposesSourceService(t *testing.T) {
	listener := bufconn.Listen(bufSize)
	grpcServer := NewGRPCServer(store.NewFileStore(t.TempDir() + "/sources.json"))
	defer grpcServer.Stop()

	go func() {
		if err := grpcServer.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Errorf("Serve() error = %v", err)
		}
	}()

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer conn.Close()

	client := sourcev1.NewSourceServiceClient(conn)
	_, err = client.AddSource(context.Background(), &sourcev1.AddSourceRequest{
		Entry: &sourcev1.SourceEntry{
			Id:   "work",
			Name: "Work",
			Path: "/tmp/work.env",
		},
	})
	if err != nil {
		t.Fatalf("AddSource() error = %v", err)
	}

	response, err := client.ListSources(context.Background(), &sourcev1.ListSourcesRequest{})
	if err != nil {
		t.Fatalf("ListSources() error = %v", err)
	}
	if len(response.GetEntries()) != 1 {
		t.Fatalf("ListSources() len = %d, want 1", len(response.GetEntries()))
	}
}

func TestRunValidatesInputs(t *testing.T) {
	err := Run(context.Background(), config.ServerConfig{}, store.NewFileStore(t.TempDir()+"/sources.json"), nil)
	if err == nil {
		t.Fatal("expected invalid config error")
	}

	cfg := config.ServerConfig{ListenAddress: "127.0.0.1:0", StoragePath: t.TempDir() + "/sources.json"}
	err = Run(context.Background(), cfg, nil, nil)
	if err == nil {
		t.Fatal("expected missing store error")
	}
}
