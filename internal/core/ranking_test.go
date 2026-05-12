package core

import "testing"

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
