package external

import (
	"bytes"
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/dinarasaurae/namecount/internal/core"
	"github.com/dinarasaurae/namecount/internal/output"
)

func TestCountExternal(t *testing.T) {
	source, err := Count(context.Background(), strings.NewReader("b\na\nb\nc\na\nd\n"), Options{
		ChunkUniqueLimit: 2,
		TempDir:          t.TempDir(),
	})
	if err != nil {
		t.Fatalf("CountExternal returned error: %v", err)
	}
	defer func() {
		_ = source.Close()
	}()

	entries, err := output.CollectEntries(context.Background(), source, core.SortName)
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

func TestCountExternalFrequencySort(t *testing.T) {
	source, err := Count(context.Background(), strings.NewReader("d\nc\nb\na\nb\na\n"), Options{
		ChunkUniqueLimit: 2,
		TempDir:          t.TempDir(),
	})
	if err != nil {
		t.Fatalf("CountExternal returned error: %v", err)
	}
	defer func() {
		_ = source.Close()
	}()

	var out bytes.Buffer
	err = output.WriteEntries(context.Background(), source, &out, core.SortFrequency, output.Options{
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

func TestCountExternalEmptyInput(t *testing.T) {
	source, err := Count(context.Background(), strings.NewReader(""), Options{
		ChunkUniqueLimit: 2,
		TempDir:          t.TempDir(),
	})
	if err != nil {
		t.Fatalf("CountExternal returned error: %v", err)
	}
	defer func() {
		_ = source.Close()
	}()

	entries, err := output.CollectEntries(context.Background(), source, core.SortName)
	if err != nil {
		t.Fatalf("CollectEntries returned error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries = %#v, want empty slice", entries)
	}
}
