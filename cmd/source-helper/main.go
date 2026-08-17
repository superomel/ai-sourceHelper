package main

import (
	"context"
	"log"
	"os"

	"github.com/superomel/ai-sourcehelper/internal/cli"
)

func main() {
	runner := &cli.Runner{
		Out: os.Stdout,
		Err: os.Stderr,
	}
	if err := runner.Run(context.Background(), os.Args[1:]); err != nil {
		log.Fatalf("source-helper: %v", err)
	}
}
