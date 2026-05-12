package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/dinarasaurae/namecount/internal/core"
	"github.com/dinarasaurae/namecount/internal/storage/memory"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("namecount", flag.ContinueOnError)
	flags.SetOutput(stderr)
}

func runMemory(ctx context.Context, file *os.File, stdout, stderr io.Writer, mode core.SortMode, top int, workers int, batchSize int) int {
	counts, err := memory.Count(ctx, file, memory.Options{
		Workers:   workers,
		BatchSize: batchSize,
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	entries, err := core.Entries(counts, mode, top)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	for _, entry := range entries {
		fmt.Fprintf(stdout, "%s:%d\n", entry.Name, entry.Count)
	}

	return 0
}
