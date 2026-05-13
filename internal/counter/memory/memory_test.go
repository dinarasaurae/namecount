package memory

import (
	"context"
	"strings"
	"testing"

	"github.com/dinarasaurae/namecount/internal/core"
)

func TestCount(t *testing.T) {
	input := strings.NewReader("Алена\nМиша\nАлёна\nДима\nАлёна\n\n  Миша  \n")

	counts, err := Count(context.Background(), input, Options{
		Workers:   1,
		BatchSize: 2,
	})
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}

	want := map[string]uint64{
		"Алена": 1,
		"Алёна": 2,
		"Миша":  2,
		"Дима":  1,
	}

	if len(counts) != len(want) {
		t.Fatalf("got %d names, want %d: %#v", len(counts), len(want), counts)
	}
	for name, wantCount := range want {
		if counts[name] != wantCount {
			t.Fatalf("count for %q = %d, want %d", name, counts[name], wantCount)
		}
	}
}

func TestCountWithWorkers(t *testing.T) {
	input := strings.NewReader("a\nb\na\nc\nb\na\n")

	counts, err := Count(context.Background(), input, Options{
		Workers:   4,
		BatchSize: 1,
	})
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}

	want := map[string]uint64{
		"a": 3,
		"b": 2,
		"c": 1,
	}

	for name, wantCount := range want {
		if counts[name] != wantCount {
			t.Fatalf("count for %q = %d, want %d", name, counts[name], wantCount)
		}
	}
}

func TestCountReturnsScannerError(t *testing.T) {
	input := strings.NewReader(strings.Repeat("a", core.MaxScannerTokenLen+1))

	_, err := Count(context.Background(), input, Options{})
	if err == nil {
		t.Fatal("expected error")
	}
}
