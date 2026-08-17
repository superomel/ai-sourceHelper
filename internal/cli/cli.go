package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	sourcev1 "github.com/superomel/ai-sourcehelper/internal/api/sourcehelper/v1"
	"github.com/superomel/ai-sourcehelper/internal/config"
	"github.com/superomel/ai-sourcehelper/internal/envfile"
	"github.com/superomel/ai-sourcehelper/internal/source"
	"github.com/superomel/ai-sourcehelper/internal/tui"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const defaultTimeout = 5 * time.Second

type Runner struct {
	In       io.Reader
	Out      io.Writer
	Err      io.Writer
	Dial     func(context.Context, string) (*grpc.ClientConn, error)
	Timeout  time.Duration
	ExitCode int
}

func (r *Runner) Run(ctx context.Context, args []string) error {
	cfg, command, commandArgs, err := parse(args, r.Err)
	if err != nil {
		return err
	}

	switch command {
	case "help", "":
		printUsage(r.Out)
		return nil
	case "list", "add", "remove", "select", "apply":
	default:
		return fmt.Errorf("unknown command %q", command)
	}

	if err := cfg.Validate(); err != nil {
		return err
	}

	timeout := r.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	dial := r.Dial
	if dial == nil {
		dial = defaultDial
	}

	conn, err := dial(ctx, cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", cfg.ServerAddress, err)
	}
	defer conn.Close()

	client := sourcev1.NewSourceServiceClient(conn)
	switch command {
	case "list":
		return r.list(ctx, client)
	case "add":
		return r.add(ctx, client, commandArgs)
	case "remove":
		return r.remove(ctx, client, commandArgs)
	case "select":
		return r.selectEntry(ctx, client)
	case "apply":
		return r.apply(ctx, client, commandArgs)
	default:
		return nil
	}
}

func (r *Runner) list(ctx context.Context, client sourcev1.SourceServiceClient) error {
	response, err := client.ListSources(ctx, &sourcev1.ListSourcesRequest{})
	if err != nil {
		return formatRPCError("list sources", err)
	}

	if len(response.GetEntries()) == 0 {
		fmt.Fprintln(r.Out, "No source entries configured.")
		return nil
	}

	for _, entry := range response.GetEntries() {
		fmt.Fprintf(r.Out, "%s\t%s\t%s\n", entry.GetId(), entry.GetName(), entry.GetPath())
	}
	return nil
}

func (r *Runner) add(ctx context.Context, client sourcev1.SourceServiceClient, args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(r.Err)

	id := fs.String("id", "", "source entry id")
	name := fs.String("name", "", "source entry name")
	path := fs.String("path", "", "source file path")
	if err := fs.Parse(args); err != nil {
		return err
	}

	entry := &sourcev1.SourceEntry{
		Id:   strings.TrimSpace(*id),
		Name: strings.TrimSpace(*name),
		Path: strings.TrimSpace(*path),
	}
	response, err := client.AddSource(ctx, &sourcev1.AddSourceRequest{Entry: entry})
	if err != nil {
		return formatRPCError("add source", err)
	}

	added := response.GetEntry()
	fmt.Fprintf(r.Out, "Added %s (%s): %s\n", added.GetName(), added.GetId(), added.GetPath())
	return nil
}

func (r *Runner) remove(ctx context.Context, client sourcev1.SourceServiceClient, args []string) error {
	fs := flag.NewFlagSet("remove", flag.ContinueOnError)
	fs.SetOutput(r.Err)

	idOrName := fs.String("id", "", "source entry id or name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*idOrName) == "" && fs.NArg() > 0 {
		*idOrName = fs.Arg(0)
	}

	if _, err := client.RemoveSource(ctx, &sourcev1.RemoveSourceRequest{IdOrName: strings.TrimSpace(*idOrName)}); err != nil {
		return formatRPCError("remove source", err)
	}

	fmt.Fprintf(r.Out, "Removed %s\n", strings.TrimSpace(*idOrName))
	return nil
}

func (r *Runner) selectEntry(ctx context.Context, client sourcev1.SourceServiceClient) error {
	response, err := client.ListSources(ctx, &sourcev1.ListSourcesRequest{})
	if err != nil {
		return formatRPCError("list sources", err)
	}

	entries := make([]source.Entry, 0, len(response.GetEntries()))
	for _, entry := range response.GetEntries() {
		entries = append(entries, source.Entry{
			ID:   entry.GetId(),
			Name: entry.GetName(),
			Path: entry.GetPath(),
		})
	}

	in := r.In
	if in == nil {
		in = os.Stdin
	}

	selected, err := tui.Select(in, r.Out, entries)
	if err != nil {
		if errors.Is(err, tui.ErrSelectionCanceled) {
			fmt.Fprintln(r.Out, "Selection canceled.")
			return nil
		}
		return err
	}

	fmt.Fprintf(r.Out, "Selected %s (%s): %s\n", selected.Name, selected.ID, selected.Path)
	return nil
}

func (r *Runner) apply(ctx context.Context, client sourcev1.SourceServiceClient, args []string) error {
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	fs.SetOutput(r.Err)

	idOrName := fs.String("id", "", "source entry id or name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*idOrName) == "" && fs.NArg() > 0 {
		*idOrName = fs.Arg(0)
	}
	if strings.TrimSpace(*idOrName) == "" {
		return fmt.Errorf("apply source: id or name is required")
	}

	response, err := client.GetSource(ctx, &sourcev1.GetSourceRequest{IdOrName: strings.TrimSpace(*idOrName)})
	if err != nil {
		return formatRPCError("get source", err)
	}

	file, err := os.Open(response.GetEntry().GetPath())
	if err != nil {
		return fmt.Errorf("open source file: %w", err)
	}
	defer file.Close()

	assignments, err := envfile.Parse(file)
	if err != nil {
		return fmt.Errorf("parse source file: %w", err)
	}

	fmt.Fprint(r.Out, envfile.RenderPOSIX(assignments))
	return nil
}

func parse(args []string, errWriter io.Writer) (config.ClientConfig, string, []string, error) {
	defaults := config.DefaultClientConfigValue()
	fs := flag.NewFlagSet("source-helper", flag.ContinueOnError)
	fs.SetOutput(errWriter)

	serverAddress := fs.String("server", defaults.ServerAddress, "source-helper server address")
	if err := fs.Parse(args); err != nil {
		return config.ClientConfig{}, "", nil, err
	}

	command := ""
	commandArgs := []string(nil)
	if fs.NArg() > 0 {
		command = fs.Arg(0)
		commandArgs = fs.Args()[1:]
	}

	return config.ClientConfig{ServerAddress: *serverAddress}, command, commandArgs, nil
}

func defaultDial(ctx context.Context, address string) (*grpc.ClientConn, error) {
	return grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
}

func formatRPCError(action string, err error) error {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		if errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("%s: timed out", action)
		}
		return fmt.Errorf("%s: %w", action, err)
	}
	return fmt.Errorf("%s: %s", action, st.Message())
}

func printUsage(out io.Writer) {
	fmt.Fprintln(out, "source-helper CLI")
	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  source-helper [--server host:port] list")
	fmt.Fprintln(out, "  source-helper [--server host:port] add --id ID --name NAME --path PATH")
	fmt.Fprintln(out, "  source-helper [--server host:port] remove --id ID")
	fmt.Fprintln(out, "  source-helper [--server host:port] select")
	fmt.Fprintln(out, "  source-helper [--server host:port] apply ID")
}
