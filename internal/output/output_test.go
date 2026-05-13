package output

import (
	"bytes"
	"context"
	"reflect"
	"testing"

	"github.com/dinarasaurae/namecount/internal/core"
)

type sliceSource []core.Entry

func (s sliceSource) ForEach(ctx context.Context, fn func(core.Entry) error) error {
	for _, entry := range s {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := fn(entry); err != nil {
			return err
		}
	}
	return nil
}

func TestWriteEntriesSortNameSortsSource(t *testing.T) {
	source := sliceSource{
		{Name: "c", Count: 1},
		{Name: "a", Count: 3},
		{Name: "b", Count: 2},
	}

	var out bytes.Buffer
	err := WriteEntries(context.Background(), source, &out, core.SortName, 0, Options{
		SortChunkSize: 1,
		TempDir:       t.TempDir(),
	})
	if err != nil {
		t.Fatalf("WriteEntries returned error: %v", err)
	}

	want := "a:3\nb:2\nc:1\n"
	if out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
}

func TestWriteEntriesSortNonePreservesSourceOrder(t *testing.T) {
	source := sliceSource{
		{Name: "c", Count: 1},
		{Name: "a", Count: 3},
		{Name: "b", Count: 2},
	}

	var out bytes.Buffer
	err := WriteEntries(context.Background(), source, &out, core.SortNone, 0, Options{})
	if err != nil {
		t.Fatalf("WriteEntries returned error: %v", err)
	}

	want := "c:1\na:3\nb:2\n"
	if out.String() != want {
		t.Fatalf("out = %q, want %q", out.String(), want)
	}
}

func TestCollectEntriesDoesNotParseFormattedOutput(t *testing.T) {
	source := sliceSource{
		{Name: "name:with:colons", Count: 2},
		{Name: "plain", Count: 1},
	}

	entries, err := CollectEntries(context.Background(), source, core.SortName, 0, Options{
		SortChunkSize: 1,
		TempDir:       t.TempDir(),
	})
	if err != nil {
		t.Fatalf("CollectEntries returned error: %v", err)
	}

	want := []core.Entry{
		{Name: "name:with:colons", Count: 2},
		{Name: "plain", Count: 1},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Fatalf("entries = %#v, want %#v", entries, want)
	}
}
