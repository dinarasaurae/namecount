package core

import (
	"cmp"
	"container/heap"
	"context"
	"errors"
	"slices"
)

type SortMode string

const (
	SortFrequency SortMode = "freq"
	SortName      SortMode = "name"
	SortNone      SortMode = "none"
)

type Entry struct {
	Name  string
	Count uint64
}

func ParseSortMode(value string) (SortMode, error) {
	switch SortMode(value) {
	case SortFrequency, SortName, SortNone:
		return SortMode(value), nil
	default:
		return "", errors.New("sort must be one of: freq, name, none")
	}
}

func Entries(counts map[string]uint64, mode SortMode, top int) ([]Entry, error) {
	if top < 0 {
		return nil, errors.New("top must be greater than or equal to zero")
	}
	if top > 0 && mode != SortFrequency {
		return nil, errors.New("top can be used only with sort=freq")
	}

	switch mode {
	case SortFrequency:
		if top > 0 {
			return TopByFrequency(counts, top), nil
		}
		entries := EntriesFromMap(counts)
		SortByFrequency(entries)
		return entries, nil
	case SortName:
		entries := EntriesFromMap(counts)
		SortByName(entries)
		return entries, nil
	case SortNone:
		return EntriesFromMap(counts), nil
	default:
		return nil, errors.New("unknown sort mode")
	}
}

func EntriesFromMap(counts map[string]uint64) []Entry {
	entries := make([]Entry, 0, len(counts))
	for name, count := range counts {
		entries = append(entries, Entry{Name: name, Count: count})
	}
	return entries
}

func SortByFrequency(entries []Entry) {
	slices.SortFunc(entries, func(a, b Entry) int {
		if a.Count != b.Count {
			return cmp.Compare(b.Count, a.Count)
		}
		return cmp.Compare(a.Name, b.Name)
	})
}

func SortByName(entries []Entry) {
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(a.Name, b.Name)
	})
}

func TopByFrequency(counts map[string]uint64, top int) []Entry {
	if top >= len(counts) {
		entries := EntriesFromMap(counts)
		SortByFrequency(entries)
		return entries
	}

	h := make(entryHeap, 0, top)
	heap.Init(&h)

	for name, count := range counts {
		entry := Entry{Name: name, Count: count}
		if h.Len() < top {
			heap.Push(&h, entry)
			continue
		}
		if IsHigherRanked(entry, h[0]) {
			h[0] = entry
			heap.Fix(&h, 0)
		}
	}

	entries := make([]Entry, len(h))
	copy(entries, h)
	SortByFrequency(entries)
	return entries
}

func TopByFrequencyFromSource(ctx context.Context, source EntrySource, top int) ([]Entry, error) {
	if top <= 0 {
		return nil, nil
	}

	h := make(entryHeap, 0, top)
	heap.Init(&h)

	err := source.ForEach(ctx, func(entry Entry) error {
		if h.Len() < top {
			heap.Push(&h, entry)
			return nil
		}
		if IsHigherRanked(entry, h[0]) {
			h[0] = entry
			heap.Fix(&h, 0)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	entries := make([]Entry, len(h))
	copy(entries, h)
	SortByFrequency(entries)
	return entries, nil
}

func IsHigherRanked(a, b Entry) bool {
	if a.Count != b.Count {
		return a.Count > b.Count
	}
	return a.Name < b.Name
}

type entryHeap []Entry

func (h *entryHeap) Len() int {
	return len(*h)
}

func (h *entryHeap) Less(i, j int) bool {
	a := (*h)[i]
	b := (*h)[j]
	if a.Count != b.Count {
		return a.Count < b.Count
	}
	return a.Name > b.Name
}

func (h *entryHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h *entryHeap) Push(x any) {
	*h = append(*h, x.(Entry))
}

func (h *entryHeap) Pop() any {
	old := *h
	n := len(old)
	entry := old[n-1]
	*h = old[:n-1]
	return entry
}
