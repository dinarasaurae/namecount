package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/dinarasaurae/namecount/internal/core"
	"github.com/dinarasaurae/namecount/internal/storage/external"
	"github.com/dinarasaurae/namecount/internal/storage/memory"
)

type appConfig struct {
	sortMode      core.SortMode
	top           int
	workers       int
	batchSize     int
	backend       string
	chunkUnique   int
	sortChunkSize int
	tempDir       string
	dbPath        string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("namecount", flag.ContinueOnError)
	flags.SetOutput(stderr)
	// туду init flags
	cfg := appConfig{
		sortMode:      mode,
		top:           *top,
		workers:       *workers,
		batchSize:     *batchSize,
		backend:       *backend,
		chunkUnique:   *chunkUnique,
		sortChunkSize: *sortChunkSize,
		tempDir:       *tempDir,
		dbPath:        *dbPath,
	}
	ctx := context.Background()
	switch cfg.backend {
	case "memory":
		return runMemory(ctx, file, stdout, stderr, cfg)
	case "external":
		return runExternal(ctx, file, stdout, stderr, cfg)
	default:
		printError(stderr, fmt.Errorf("internal error: unsupported backend %q", cfg.backend))
		return 1
	}
}

func runMemory(ctx context.Context, file *os.File, stdout, stderr io.Writer, cfg appConfig) int {
	counts, err := memory.Count(ctx, file, memory.Options{
		Workers:   cfg.workers,
		BatchSize: cfg.batchSize,
	})
	if err != nil {
		printError(stderr, err)
		return 1
	}

	entries, err := core.Entries(counts, cfg.sortMode, cfg.top)
	if err != nil {
		printError(stderr, err)
		return 1
	}

	for _, entry := range entries {
		if _, err := fmt.Fprintf(stdout, "%s:%d\n", entry.Name, entry.Count); err != nil {
			printError(stderr, err)
			return 1
		}
	}

	return 0
}

func runExternal(ctx context.Context, file *os.File, stdout, stderr io.Writer, cfg appConfig) int {
	source, err := external.Count(ctx, file, external.Options{
		ChunkUniqueLimit: cfg.chunkUnique,
		TempDir:          cfg.tempDir,
	})
	if err != nil {
		printError(stderr, err)
		return 1
	}
	defer func() {
		_ = source.Close()
	}()

	return 0
}

func printError(w io.Writer, err error) {
	_, _ = fmt.Fprintln(w, err)
}
