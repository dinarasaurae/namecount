package core

import (
	"cmp"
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

func IsHigherRanked(a, b Entry) bool {
	if a.Count != b.Count {
		return a.Count > b.Count
	}
	return a.Name < b.Name
}
