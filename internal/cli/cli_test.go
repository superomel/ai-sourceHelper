package cli

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/superomel/ai-sourcehelper/internal/server"
	"github.com/superomel/ai-sourcehelper/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestRunnerAddListRemove(t *testing.T) {
	runner, cleanup := newTestRunner(t)
	defer cleanup()

	if err := runner.Run(context.Background(), []string{
		"--server", "127.0.0.1:1",
		"add",
		"--id", "work",
		"--name", "Work",
		"--path", "/tmp/work.env",
	}); err != nil {
		t.Fatalf("Run(add) error = %v", err)
	}
	if got := runner.Out.(*bytes.Buffer).String(); !strings.Contains(got, "Added Work (work): /tmp/work.env") {
		t.Fatalf("add output = %q", got)
	}

	runner.Out.(*bytes.Buffer).Reset()
	if err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "list"}); err != nil {
		t.Fatalf("Run(list) error = %v", err)
	}
	if got := runner.Out.(*bytes.Buffer).String(); !strings.Contains(got, "work\tWork\t/tmp/work.env") {
		t.Fatalf("list output = %q", got)
	}

	runner.Out.(*bytes.Buffer).Reset()
	if err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "remove", "--id", "work"}); err != nil {
		t.Fatalf("Run(remove) error = %v", err)
	}
	if got := runner.Out.(*bytes.Buffer).String(); !strings.Contains(got, "Removed work") {
		t.Fatalf("remove output = %q", got)
	}

	runner.Out.(*bytes.Buffer).Reset()
	if err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "list"}); err != nil {
		t.Fatalf("Run(list empty) error = %v", err)
	}
	if got := runner.Out.(*bytes.Buffer).String(); !strings.Contains(got, "No source entries configured.") {
		t.Fatalf("empty list output = %q", got)
	}
}

func TestRunnerSelect(t *testing.T) {
	runner, cleanup := newTestRunner(t)
	defer cleanup()

	if err := runner.Run(context.Background(), []string{
		"--server", "127.0.0.1:1",
		"add",
		"--id", "work",
		"--name", "Work",
		"--path", "/tmp/work.env",
	}); err != nil {
		t.Fatalf("Run(add work) error = %v", err)
	}
	if err := runner.Run(context.Background(), []string{
		"--server", "127.0.0.1:1",
		"add",
		"--id", "home",
		"--name", "Home",
		"--path", "/tmp/home.env",
	}); err != nil {
		t.Fatalf("Run(add home) error = %v", err)
	}

	runner.Out.(*bytes.Buffer).Reset()
	runner.In = strings.NewReader("j\n\n")
	if err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "select"}); err != nil {
		t.Fatalf("Run(select) error = %v", err)
	}
	if got := runner.Out.(*bytes.Buffer).String(); !strings.Contains(got, "Selected Work (work): /tmp/work.env") {
		t.Fatalf("select output = %q", got)
	}
}

func TestRunnerSelectCancel(t *testing.T) {
	runner, cleanup := newTestRunner(t)
	defer cleanup()

	runner.In = strings.NewReader("q\n")
	if err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "select"}); err != nil {
		t.Fatalf("Run(select cancel) error = %v", err)
	}
	if got := runner.Out.(*bytes.Buffer).String(); !strings.Contains(got, "Selection canceled.") {
		t.Fatalf("select cancel output = %q", got)
	}
}

func TestRunnerApply(t *testing.T) {
	runner, cleanup := newTestRunner(t)
	defer cleanup()

	envPath := filepath.Join(t.TempDir(), "work.env")
	if err := os.WriteFile(envPath, []byte("APP_ENV=dev\nMESSAGE='hello world'\nQUOTE=\"it's fine\"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := runner.Run(context.Background(), []string{
		"--server", "127.0.0.1:1",
		"add",
		"--id", "work",
		"--name", "Work",
		"--path", envPath,
	}); err != nil {
		t.Fatalf("Run(add) error = %v", err)
	}

	runner.Out.(*bytes.Buffer).Reset()
	if err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "apply", "work"}); err != nil {
		t.Fatalf("Run(apply) error = %v", err)
	}

	want := "export APP_ENV='dev'\nexport MESSAGE='hello world'\nexport QUOTE='it'\\''s fine'\n"
	if got := runner.Out.(*bytes.Buffer).String(); got != want {
		t.Fatalf("apply output = %q, want %q", got, want)
	}
}

func TestRunnerApplyParseErrorDoesNotLeakValue(t *testing.T) {
	runner, cleanup := newTestRunner(t)
	defer cleanup()

	envPath := filepath.Join(t.TempDir(), "secret.env")
	if err := os.WriteFile(envPath, []byte("SECRET=do not leak\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := runner.Run(context.Background(), []string{
		"--server", "127.0.0.1:1",
		"add",
		"--id", "secret",
		"--name", "Secret",
		"--path", envPath,
	}); err != nil {
		t.Fatalf("Run(add) error = %v", err)
	}

	err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "apply", "secret"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "unquoted value contains whitespace") {
		t.Fatalf("error = %q", err.Error())
	}
	if strings.Contains(err.Error(), "do not leak") {
		t.Fatalf("error leaked secret value: %q", err.Error())
	}
}

func TestRunnerReturnsClearErrors(t *testing.T) {
	runner, cleanup := newTestRunner(t)
	defer cleanup()

	err := runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "add", "--name", "Work", "--path", "/tmp/work.env"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "add source: source entry id is required") {
		t.Fatalf("error = %q", err.Error())
	}

	err = runner.Run(context.Background(), []string{"--server", "127.0.0.1:1", "remove", "--id", "missing"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "remove source: source entry not found") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestRunnerRejectsInvalidClientConfig(t *testing.T) {
	runner := &Runner{
		Out: &bytes.Buffer{},
		Err: &bytes.Buffer{},
	}

	err := runner.Run(context.Background(), []string{"--server", "localhost", "list"})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid client server address") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestRunnerHelpDoesNotDial(t *testing.T) {
	var out bytes.Buffer
	runner := &Runner{
		Out: &out,
		Err: &bytes.Buffer{},
		Dial: func(context.Context, string) (*grpc.ClientConn, error) {
			t.Fatal("help should not dial")
			return nil, nil
		},
	}

	if err := runner.Run(context.Background(), nil); err != nil {
		t.Fatalf("Run(help) error = %v", err)
	}
	if !strings.Contains(out.String(), "source-helper CLI") {
		t.Fatalf("help output = %q", out.String())
	}
}

func newTestRunner(t *testing.T) (*Runner, func()) {
	t.Helper()

	listener := bufconn.Listen(1024 * 1024)
	grpcServer := server.NewGRPCServer(store.NewFileStore(t.TempDir() + "/sources.json"))

	go func() {
		if err := grpcServer.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Errorf("Serve() error = %v", err)
		}
	}()

	runner := &Runner{
		Out: &bytes.Buffer{},
		Err: &bytes.Buffer{},
		Dial: func(ctx context.Context, _ string) (*grpc.ClientConn, error) {
			return grpc.NewClient(
				"passthrough:///bufnet",
				grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
					return listener.Dial()
				}),
				grpc.WithTransportCredentials(insecure.NewCredentials()),
			)
		},
	}

	return runner, func() {
		grpcServer.Stop()
		listener.Close()
	}
}
