package external

import (
	"bufio"
	"container/heap"
	"context"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/dinarasaurae/namecount/internal/core"
	"github.com/dinarasaurae/namecount/internal/entryfile"
)

type Options struct {
	ChunkUniqueLimit int
	TempDir          string
}

func Count(ctx context.Context, r io.Reader, opts Options) (*entryfile.File, error) {
	if ctx == nil {
		return nil, core.ErrNilContext
	}
	if opts.ChunkUniqueLimit <= 0 {
		opts.ChunkUniqueLimit = core.DefaultChunkUniqueLimit
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), core.MaxScannerTokenLen)

	counts := make(map[string]uint64)
	paths := make([]string, 0)

	cleanup := func() {
		for _, path := range paths {
			_ = os.Remove(path)
		}
	}

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			cleanup()
			return nil, ctx.Err()
		default:
		}

		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}

		counts[name]++
		if len(counts) >= opts.ChunkUniqueLimit {
			path, err := writeNameChunk(opts.TempDir, counts)
			if err != nil {
				cleanup()
				return nil, err
			}
			paths = append(paths, path)
			counts = make(map[string]uint64)
		}
	}

	if err := scanner.Err(); err != nil {
		cleanup()
		return nil, err
	}

	if len(counts) > 0 {
		path, err := writeNameChunk(opts.TempDir, counts)
		if err != nil {
			cleanup()
			return nil, err
		}
		paths = append(paths, path)
	}

	result, err := mergeNameChunks(ctx, opts.TempDir, paths)
	if err != nil {
		cleanup()
		return nil, err
	}

	for _, path := range paths {
		_ = os.Remove(path)
	}

	return result, nil
}

func writeNameChunk(tempDir string, counts map[string]uint64) (string, error) {
	entries := core.EntriesFromMap(counts)
	core.SortByName(entries)
	return entryfile.WriteChunk(tempDir, "namecount-name-*.entries", entries)
}

func mergeNameChunks(ctx context.Context, tempDir string, paths []string) (*entryfile.File, error) {
	result, err := os.CreateTemp(tempDir, "namecount-result-*.entries")
	if err != nil {
		return nil, err
	}
	resultPath := result.Name()
	writer := bufio.NewWriter(result)
	cleanupResult := func(err error) error {
		return errors.Join(err, result.Close(), os.Remove(resultPath))
	}

	readers, err := entryfile.OpenReaders(paths)
	if err != nil {
		return nil, cleanupResult(err)
	}
	defer entryfile.CloseReaders(readers)

	h := make(nameMergeHeap, 0, len(readers))
	for _, reader := range readers {
		ok, err := reader.Next()
		if err != nil {
			return nil, cleanupResult(err)
		}
		if ok {
			heap.Push(&h, reader)
		}
	}

	for h.Len() > 0 {
		select {
		case <-ctx.Done():
			return nil, cleanupResult(ctx.Err())
		default:
		}

		reader := heap.Pop(&h).(*entryfile.Reader)
		name := reader.Entry.Name
		count := reader.Entry.Count

		ok, err := reader.Next()
		if err != nil {
			return nil, cleanupResult(err)
		}
		if ok {
			heap.Push(&h, reader)
		}

		for h.Len() > 0 && h[0].Entry.Name == name {
			reader := heap.Pop(&h).(*entryfile.Reader)
			count += reader.Entry.Count

			ok, err := reader.Next()
			if err != nil {
				return nil, cleanupResult(err)
			}
			if ok {
				heap.Push(&h, reader)
			}
		}

		if err := entryfile.WriteEntry(writer, core.Entry{Name: name, Count: count}); err != nil {
			return nil, cleanupResult(err)
		}
	}

	if err := writer.Flush(); err != nil {
		return nil, cleanupResult(err)
	}
	if err := result.Close(); err != nil {
		return nil, errors.Join(err, os.Remove(resultPath))
	}

	return &entryfile.File{Path: resultPath, RemoveOnClose: true}, nil
}

type nameMergeHeap []*entryfile.Reader

func (h *nameMergeHeap) Len() int {
	return len(*h)
}

func (h *nameMergeHeap) Less(i, j int) bool {
	return (*h)[i].Entry.Name < (*h)[j].Entry.Name
}

func (h *nameMergeHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h *nameMergeHeap) Push(x any) {
	*h = append(*h, x.(*entryfile.Reader))
}

func (h *nameMergeHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}
