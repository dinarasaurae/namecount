package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/dinarasaurae/namecount/internal/core"
	"github.com/dinarasaurae/namecount/internal/counter/external"
	"github.com/dinarasaurae/namecount/internal/counter/memory"
	"github.com/dinarasaurae/namecount/internal/counter/pebble"
	"github.com/dinarasaurae/namecount/internal/output"
)

type appConfig struct {
	sortMode      core.SortMode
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

	sortValue := flags.String("sort", string(core.SortFrequency), "output order: freq, name, none")
	workers := flags.Int("workers", memory.DefaultWorkers, "number of worker goroutines")
	batchSize := flags.Int("batch-size", memory.DefaultBatchSize, "number of lines per worker batch")
	backend := flags.String("backend", "memory", "counting backend: memory, external, pebble")
	chunkUnique := flags.Int("chunk-unique", core.DefaultChunkUniqueLimit, "max unique names per disk chunk or Pebble flush")
	sortChunkSize := flags.Int("sort-chunk-size", output.DefaultSortChunkSize, "max entries per sorted output temp chunk")
	tempDir := flags.String("temp-dir", "", "directory for temporary files")
	dbPath := flags.String("db-path", "", "path for pebble backend storage")

	flags.Usage = func() {
		_, _ = fmt.Fprintf(flags.Output(), "Usage: namecount [flags] FILE\n")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}

	mode, err := core.ParseSortMode(*sortValue)
	if err != nil {
		printValidationError(stderr, flags.Name(), err)
		return 2
	}

	cfg := appConfig{
		sortMode:      mode,
		workers:       *workers,
		batchSize:     *batchSize,
		backend:       *backend,
		chunkUnique:   *chunkUnique,
		sortChunkSize: *sortChunkSize,
		tempDir:       *tempDir,
		dbPath:        *dbPath,
	}

	if err := validateConfig(cfg); err != nil {
		printValidationError(stderr, flags.Name(), err)
		return 2
	}

	file, err := os.Open(flags.Arg(0))
	if err != nil {
		printError(stderr, err)
		return 1
	}
	defer func() {
		_ = file.Close()
	}()

	ctx := context.Background()
	switch cfg.backend {
	case "memory":
		return runMemory(ctx, file, stdout, stderr, cfg)
	case "external":
		return runExternal(ctx, file, stdout, stderr, cfg)
	case "pebble":
		return runPebble(ctx, file, stdout, stderr, cfg)
	default:
		printError(stderr, fmt.Errorf("internal error: unsupported backend %q", cfg.backend))
		return 1
	}
}

func validateConfig(cfg appConfig) error {
	switch cfg.backend {
	case "memory":
		return validateMemoryConfig(cfg)
	case "external":
		return validateDiskConfig(cfg)
	case "pebble":
		return validateDiskConfig(cfg)
	default:
		return errors.New("backend must be one of: memory, external, pebble")
	}
}

func validateMemoryConfig(cfg appConfig) error {
	if cfg.workers <= 0 {
		return errors.New("workers must be greater than zero")
	}
	if cfg.batchSize <= 0 {
		return errors.New("batch-size must be greater than zero")
	}
	return nil
}

func validateDiskConfig(cfg appConfig) error {
	if cfg.chunkUnique <= 0 {
		return errors.New("chunk-unique must be greater than zero")
	}
	if needsSortChunks(cfg) && cfg.sortChunkSize <= 0 {
		return errors.New("sort-chunk-size must be greater than zero")
	}
	return nil
}

func needsSortChunks(cfg appConfig) bool {
	return cfg.sortMode == core.SortName || cfg.sortMode == core.SortFrequency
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

	entries, err := core.Entries(counts, cfg.sortMode)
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

	err = output.WriteEntries(ctx, source, stdout, cfg.sortMode, output.Options{
		SortChunkSize: cfg.sortChunkSize,
		TempDir:       cfg.tempDir,
	})
	if err != nil {
		printError(stderr, err)
		return 1
	}

	return 0
}

func runPebble(ctx context.Context, file *os.File, stdout, stderr io.Writer, cfg appConfig) int {
	source, err := pebble.Count(ctx, file, pebble.Options{
		FlushUniqueLimit: cfg.chunkUnique,
		Path:             cfg.dbPath,
		TempDir:          cfg.tempDir,
	})
	if err != nil {
		printError(stderr, err)
		return 1
	}
	defer func() {
		_ = source.Close()
	}()

	err = output.WriteEntries(ctx, source, stdout, cfg.sortMode, output.Options{
		SortChunkSize: cfg.sortChunkSize,
		TempDir:       cfg.tempDir,
	})
	if err != nil {
		printError(stderr, err)
		return 1
	}

	return 0
}

func printError(w io.Writer, err error) {
	_, _ = fmt.Fprintln(w, err)
}

func printValidationError(w io.Writer, command string, err error) {
	printError(w, err)
	printUsageHint(w, command)
}

func printUsageHint(w io.Writer, command string) {
	_, _ = fmt.Fprintf(w, "Run '%s -help' for usage.\n", command)
}
