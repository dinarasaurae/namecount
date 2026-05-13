package memory

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync"

	"github.com/dinarasaurae/namecount/internal/core"
)

const (
	DefaultWorkers   = 1
	DefaultBatchSize = 8192
)

type Options struct {
	Workers   int
	BatchSize int
}

func Count(ctx context.Context, r io.Reader, opts Options) (map[string]uint64, error) {
	if ctx == nil {
		return nil, core.ErrNilContext
	}

	opts = normalizeCountOptions(opts)
	jobs := make(chan []string, opts.Workers*2)
	results := make(chan map[string]uint64, opts.Workers)

	var wg sync.WaitGroup
	for range opts.Workers {
		wg.Add(1)
		go func() {
			defer wg.Done()

			local := make(map[string]uint64)
			for batch := range jobs {
				for _, line := range batch {
					name := strings.TrimSpace(line)
					if name != "" {
						local[name]++
					}
				}
			}

			results <- local
		}()
	}

	readErr := readBatches(ctx, r, opts.BatchSize, jobs)
	close(jobs)
	wg.Wait()
	close(results)

	if readErr != nil {
		return nil, readErr
	}

	counts := make(map[string]uint64)
	for local := range results {
		for name, count := range local {
			counts[name] += count
		}
	}

	return counts, nil
}

func normalizeCountOptions(opts Options) Options {
	if opts.Workers <= 0 {
		opts.Workers = DefaultWorkers
	}
	if opts.BatchSize <= 0 {
		opts.BatchSize = DefaultBatchSize
	}
	return opts
}

func readBatches(ctx context.Context, r io.Reader, batchSize int, jobs chan<- []string) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), core.MaxScannerTokenLen)

	batch := make([]string, 0, batchSize)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		batch = append(batch, scanner.Text())
		if len(batch) == batchSize {
			if err := sendBatch(ctx, jobs, batch); err != nil {
				return err
			}
			batch = make([]string, 0, batchSize)
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	if len(batch) > 0 {
		return sendBatch(ctx, jobs, batch)
	}

	return nil
}

func sendBatch(ctx context.Context, jobs chan<- []string, batch []string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case jobs <- batch:
		return nil
	}
}
