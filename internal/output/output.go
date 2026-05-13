package output

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/dinarasaurae/namecount/internal/core"
	"github.com/dinarasaurae/namecount/internal/entryfile"
)

const DefaultSortChunkSize = 100000

type Options struct {
	SortChunkSize int
	TempDir       string
}

func WriteEntries(ctx context.Context, source core.EntrySource, w io.Writer, mode core.SortMode, top int, opts Options) error {
	if ctx == nil {
		return core.ErrNilContext
	}
	if source == nil {
		return errors.New("entry source is nil")
	}
	if top < 0 {
		return errors.New("top must be greater than or equal to zero")
	}
	if top > 0 && mode != core.SortFrequency {
		return errors.New("top can be used only with sort=freq")
	}
	if opts.SortChunkSize <= 0 {
		opts.SortChunkSize = DefaultSortChunkSize
	}

	switch mode {
	case core.SortFrequency:
		if top > 0 {
			entries, err := topFromSource(ctx, source, top)
			if err != nil {
				return err
			}
			return writeEntriesToWriter(w, entries)
		}
		return writeFrequencySorted(ctx, source, w, opts)
	case core.SortName:
		return writeNameSorted(ctx, source, w, opts)
	case core.SortNone:
		return source.ForEach(ctx, func(entry core.Entry) error {
			_, err := fmt.Fprintf(w, "%s:%d\n", entry.Name, entry.Count)
			return err
		})
	default:
		return errors.New("unknown sort mode")
	}
}

func CollectEntries(ctx context.Context, source core.EntrySource, mode core.SortMode, top int) ([]core.Entry, error) {
	if ctx == nil {
		return nil, core.ErrNilContext
	}
	if source == nil {
		return nil, errors.New("entry source is nil")
	}
	if top < 0 {
		return nil, errors.New("top must be greater than or equal to zero")
	}
	if top > 0 && mode != core.SortFrequency {
		return nil, errors.New("top can be used only with sort=freq")
	}

	switch mode {
	case core.SortFrequency:
		if top > 0 {
			return topFromSource(ctx, source, top)
		}
		entries, err := collectEntries(ctx, source)
		if err != nil {
			return nil, err
		}
		core.SortByFrequency(entries)
		return entries, nil
	case core.SortName:
		entries, err := collectEntries(ctx, source)
		if err != nil {
			return nil, err
		}
		core.SortByName(entries)
		return entries, nil
	case core.SortNone:
		return collectEntries(ctx, source)
	default:
		return nil, errors.New("unknown sort mode")
	}
}

func writeFrequencySorted(ctx context.Context, source core.EntrySource, w io.Writer, opts Options) error {
	return writeSorted(ctx, source, w, opts, writeFrequencyChunk, mergeFrequencyChunks)
}

func writeNameSorted(ctx context.Context, source core.EntrySource, w io.Writer, opts Options) error {
	return writeSorted(ctx, source, w, opts, writeNameChunk, mergeNameChunks)
}

func collectEntries(ctx context.Context, source core.EntrySource) ([]core.Entry, error) {
	entries := make([]core.Entry, 0)
	err := source.ForEach(ctx, func(entry core.Entry) error {
		entries = append(entries, entry)
		return nil
	})
	return entries, err
}

type chunkWriter func(string, []core.Entry) (string, error)
type chunkMerger func(context.Context, []string, io.Writer) error

func writeSorted(ctx context.Context, source core.EntrySource, w io.Writer, opts Options, writeChunk chunkWriter, mergeChunks chunkMerger) error {
	paths := make([]string, 0)
	chunk := make([]core.Entry, 0, opts.SortChunkSize)

	cleanup := func() {
		for _, path := range paths {
			_ = os.Remove(path)
		}
	}

	err := source.ForEach(ctx, func(entry core.Entry) error {
		chunk = append(chunk, entry)
		if len(chunk) < opts.SortChunkSize {
			return nil
		}

		path, err := writeChunk(opts.TempDir, chunk)
		if err != nil {
			return err
		}
		paths = append(paths, path)
		chunk = make([]core.Entry, 0, opts.SortChunkSize)
		return nil
	})
	if err != nil {
		cleanup()
		return err
	}

	if len(chunk) > 0 {
		path, err := writeChunk(opts.TempDir, chunk)
		if err != nil {
			cleanup()
			return err
		}
		paths = append(paths, path)
	}

	if err := mergeChunks(ctx, paths, w); err != nil {
		cleanup()
		return err
	}

	cleanup()
	return nil
}

func writeFrequencyChunk(tempDir string, entries []core.Entry) (string, error) {
	copied := make([]core.Entry, len(entries))
	copy(copied, entries)
	core.SortByFrequency(copied)
	return entryfile.WriteChunk(tempDir, "namecount-freq-*.entries", copied)
}

func writeNameChunk(tempDir string, entries []core.Entry) (string, error) {
	copied := make([]core.Entry, len(entries))
	copy(copied, entries)
	core.SortByName(copied)
	return entryfile.WriteChunk(tempDir, "namecount-name-*.entries", copied)
}

func mergeFrequencyChunks(ctx context.Context, paths []string, w io.Writer) error {
	return mergeEntryChunks(ctx, paths, w, func(a, b core.Entry) bool {
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		return a.Name < b.Name
	})
}

func mergeNameChunks(ctx context.Context, paths []string, w io.Writer) error {
	return mergeEntryChunks(ctx, paths, w, func(a, b core.Entry) bool {
		return a.Name < b.Name
	})
}

func mergeEntryChunks(ctx context.Context, paths []string, w io.Writer, less entryLessFunc) error {
	readers, err := entryfile.OpenReaders(paths)
	if err != nil {
		return err
	}
	defer entryfile.CloseReaders(readers)

	h := entryMergeHeap{
		readers: make([]*entryfile.Reader, 0, len(readers)),
		less:    less,
	}
	for _, reader := range readers {
		ok, err := reader.Next()
		if err != nil {
			return err
		}
		if ok {
			heap.Push(&h, reader)
		}
	}

	for h.Len() > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		reader := heap.Pop(&h).(*entryfile.Reader)
		if _, err := fmt.Fprintf(w, "%s:%d\n", reader.Entry.Name, reader.Entry.Count); err != nil {
			return err
		}

		ok, err := reader.Next()
		if err != nil {
			return err
		}
		if ok {
			heap.Push(&h, reader)
		}
	}

	return nil
}

func topFromSource(ctx context.Context, source core.EntrySource, top int) ([]core.Entry, error) {
	return core.TopByFrequencyFromSource(ctx, source, top)
}

func writeEntriesToWriter(w io.Writer, entries []core.Entry) error {
	for _, entry := range entries {
		if _, err := fmt.Fprintf(w, "%s:%d\n", entry.Name, entry.Count); err != nil {
			return err
		}
	}
	return nil
}

type entryLessFunc func(a, b core.Entry) bool

type entryMergeHeap struct {
	readers []*entryfile.Reader
	less    entryLessFunc
}

func (h *entryMergeHeap) Len() int {
	return len(h.readers)
}

func (h *entryMergeHeap) Less(i, j int) bool {
	return h.less(h.readers[i].Entry, h.readers[j].Entry)
}

func (h *entryMergeHeap) Swap(i, j int) {
	h.readers[i], h.readers[j] = h.readers[j], h.readers[i]
}

func (h *entryMergeHeap) Push(x any) {
	h.readers = append(h.readers, x.(*entryfile.Reader))
}

func (h *entryMergeHeap) Pop() any {
	old := h.readers
	n := len(old)
	item := old[n-1]
	h.readers = old[:n-1]
	return item
}
