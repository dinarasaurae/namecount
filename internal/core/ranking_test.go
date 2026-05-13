package core

import (
	"reflect"
	"testing"
)

func TestEntriesSortByFrequency(t *testing.T) {
	counts := map[string]uint64{
		"Миша":  1,
		"Алёна": 2,
		"Дима":  1,
		"Борис": 2,
	}

	entries, err := Entries(counts, SortFrequency, 0)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}

	want := []Entry{
		{Name: "Алёна", Count: 2},
		{Name: "Борис", Count: 2},
		{Name: "Дима", Count: 1},
		{Name: "Миша", Count: 1},
	}

	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}

func TestEntriesSortByName(t *testing.T) {
	counts := map[string]uint64{
		"c": 1,
		"a": 3,
		"b": 2,
	}

	entries, err := Entries(counts, SortName, 0)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}

	want := []Entry{
		{Name: "a", Count: 3},
		{Name: "b", Count: 2},
		{Name: "c", Count: 1},
	}

	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}

func TestEntriesTopByFrequency(t *testing.T) {
	counts := map[string]uint64{
		"a": 5,
		"b": 5,
		"c": 5,
		"d": 4,
	}

	entries, err := Entries(counts, SortFrequency, 2)
	if err != nil {
		t.Fatalf("Entries returned error: %v", err)
	}

	want := []Entry{
		{Name: "a", Count: 5},
		{Name: "b", Count: 5},
	}

	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}

func TestTopByFrequencyWithLimitAboveSize(t *testing.T) {
	counts := map[string]uint64{
		"b": 2,
		"a": 2,
	}

	entries := TopByFrequency(counts, 10)

	want := []Entry{
		{Name: "a", Count: 2},
		{Name: "b", Count: 2},
	}

	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}

func TestTopByFrequencyTieBreak(t *testing.T) {
	counts := map[string]uint64{
		"c": 1,
		"a": 1,
		"b": 1,
	}

	entries := TopByFrequency(counts, 1)

	want := []Entry{{Name: "a", Count: 1}}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}

func TestEntriesRejectsTopWithNameSort(t *testing.T) {
	_, err := Entries(map[string]uint64{"a": 1}, SortName, 1)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseSortMode(t *testing.T) {
	mode, err := ParseSortMode("freq")
	if err != nil {
		t.Fatalf("ParseSortMode returned error: %v", err)
	}
	if mode != SortFrequency {
		t.Fatalf("mode = %q, want %q", mode, SortFrequency)
	}

	_, err = ParseSortMode("bad")
	if err == nil {
		t.Fatal("expected error")
	}
}
