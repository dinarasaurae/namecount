package pebble

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dinarasaurae/namecount/internal/core"
	"github.com/dinarasaurae/namecount/internal/output"
)

func TestCount(t *testing.T) {
	store, err := Count(context.Background(), strings.NewReader("b\na\nb\nc\na\nd\n"), Options{
		FlushUniqueLimit: 2,
		TempDir:          t.TempDir(),
	})
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	defer func() {
		_ = store.Close()
	}()

	entries, err := output.CollectEntries(context.Background(), store, core.SortName)
	if err != nil {
		t.Fatalf("CollectEntries returned error: %v", err)
	}

	want := []core.Entry{
		{Name: "a", Count: 2},
		{Name: "b", Count: 2},
		{Name: "c", Count: 1},
		{Name: "d", Count: 1},
	}

	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}

func TestFrequencySort(t *testing.T) {
	store, err := Count(context.Background(), strings.NewReader("d\nc\nb\na\nb\na\n"), Options{
		FlushUniqueLimit: 2,
		TempDir:          t.TempDir(),
	})
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	defer func() {
		_ = store.Close()
	}()

	var out bytes.Buffer
	err = output.WriteEntries(context.Background(), store, &out, core.SortFrequency, output.Options{
		SortChunkSize: 2,
		TempDir:       t.TempDir(),
	})
	if err != nil {
		t.Fatalf("WriteEntries returned error: %v", err)
	}

	want := "a:2\nb:2\nc:1\nd:1\n"
	if out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
}

func TestWithDBPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "counts.pebble")

	store, err := Count(context.Background(), strings.NewReader("a\nb\na\n"), Options{
		FlushUniqueLimit: 1,
		Path:             path,
	})
	if err != nil {
		t.Fatalf("Count returned error: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat returned error: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("path is not a directory")
	}
}

func TestWithDBPathResetsPreviousData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "counts.pebble")

	store, err := Count(context.Background(), strings.NewReader("stale\nstale\n"), Options{
		FlushUniqueLimit: 1,
		Path:             path,
	})
	if err != nil {
		t.Fatalf("first Count returned error: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("first Close returned error: %v", err)
	}

	store, err = Count(context.Background(), strings.NewReader("a\nb\na\n"), Options{
		FlushUniqueLimit: 1,
		Path:             path,
	})
	if err != nil {
		t.Fatalf("second Count returned error: %v", err)
	}
	defer func() {
		_ = store.Close()
	}()

	entries, err := output.CollectEntries(context.Background(), store, core.SortName)
	if err != nil {
		t.Fatalf("CollectEntries returned error: %v", err)
	}

	want := []core.Entry{
		{Name: "a", Count: 2},
		{Name: "b", Count: 1},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}
