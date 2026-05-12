package entryfile

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dinarasaurae/namecount/internal/core"
)

func TestWriteReadRoundTrip(t *testing.T) {
	entries := []core.Entry{
		{Name: "Алёна", Count: 2},
		{Name: "name:with:colons", Count: 1},
		{Name: "имя с пробелами", Count: 42},
	}

	path, err := WriteChunk(t.TempDir(), "entries-*.tmp", entries)
	if err != nil {
		t.Fatalf("WriteChunk returned error: %v", err)
	}

	readers, err := OpenReaders([]string{path})
	if err != nil {
		t.Fatalf("OpenReaders returned error: %v", err)
	}
	defer CloseReaders(readers)

	got := make([]core.Entry, 0, len(entries))
	reader := readers[0]
	for {
		ok, err := reader.Next()
		if err != nil {
			t.Fatalf("Next returned error: %v", err)
		}
		if !ok {
			break
		}
		got = append(got, reader.Entry)
	}

	if !reflect.DeepEqual(got, entries) {
		t.Fatalf("entries = %#v, want %#v", got, entries)
	}
}

func TestReadEntryWithoutTrailingNewline(t *testing.T) {
	entry, err := ReadEntry(bufio.NewReader(strings.NewReader("0JDQu9GR0L3QsA==\t2")))
	if err != nil {
		t.Fatalf("ReadEntry returned error: %v", err)
	}

	want := core.Entry{Name: "Алёна", Count: 2}
	if entry != want {
		t.Fatalf("entry = %#v, want %#v", entry, want)
	}
}

func TestReadEntryRejectsCorruptLine(t *testing.T) {
	tests := []string{
		"missing-tab\n",
		"not-base64\t1\n",
		"0JDQu9GR0L3QsA==\tnot-count\n",
	}

	for _, line := range tests {
		t.Run(line, func(t *testing.T) {
			_, err := ReadEntry(bufio.NewReader(strings.NewReader(line)))
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestFileForEach(t *testing.T) {
	entries := []core.Entry{
		{Name: "a", Count: 1},
		{Name: "b", Count: 2},
	}
	path, err := WriteChunk(t.TempDir(), "entries-*.tmp", entries)
	if err != nil {
		t.Fatalf("WriteChunk returned error: %v", err)
	}

	file := &File{Path: path}
	got := make([]core.Entry, 0, len(entries))
	err = file.ForEach(context.Background(), func(entry core.Entry) error {
		got = append(got, entry)
		return nil
	})
	if err != nil {
		t.Fatalf("ForEach returned error: %v", err)
	}

	if !reflect.DeepEqual(got, entries) {
		t.Fatalf("entries = %#v, want %#v", got, entries)
	}
}

func TestFileCloseRemovesTempFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entries.tmp")
	if err := os.WriteFile(path, []byte("YQ==\t1\n"), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	file := &File{Path: path, RemoveOnClose: true}
	if err := file.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Stat error = %v, want not exist", err)
	}
}
