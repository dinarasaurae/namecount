package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	err := os.WriteFile(path, []byte("Алена\nМиша\nАлёна\nДима\nАлёна\n"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}

	want := "Алёна:2\nАлена:1\nДима:1\nМиша:1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunWithWorkers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	err := os.WriteFile(path, []byte("a\nb\na\nc\nb\na\n"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-workers=2", "-batch-size=2", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}

	want := "a:3\nb:2\nc:1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunWithExternalBackend(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	err := os.WriteFile(path, []byte("b\na\nb\nc\na\n"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-backend=external", "-workers=0", "-chunk-unique=2", "-sort-chunk-size=2", "-temp-dir=" + dir, path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}

	want := "a:2\nb:2\nc:1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunWithPebbleBackend(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	err := os.WriteFile(path, []byte("b\na\nb\nc\na\n"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-backend=pebble", "-chunk-unique=2", "-sort-chunk-size=2", "-temp-dir=" + dir, path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}

	want := "a:2\nb:2\nc:1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunRejectsInvalidFlags(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-sort=bad", "names.txt"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if stderr.Len() == 0 {
		t.Fatal("expected stderr")
	}
	if !strings.Contains(stderr.String(), "Run 'namecount -help' for usage.") {
		t.Fatalf("stderr = %q, want usage hint", stderr.String())
	}
}

func TestRunRejectsMemoryWorkerFlagOnlyForMemory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	err := os.WriteFile(path, []byte("a\n"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-backend=memory", "-workers=0", path}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "workers must be greater than zero") {
		t.Fatalf("stderr = %q, want workers error", stderr.String())
	}
}

func TestRunRejectsDiskChunkFlagOnlyForDiskBackends(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	err := os.WriteFile(path, []byte("a\n"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-backend=memory", "-chunk-unique=0", path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunIgnoresSortChunkSizeWhenNoSortChunksAreNeeded(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")
	err := os.WriteFile(path, []byte("a\nb\na\n"), 0o600)
	if err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-backend=external", "-sort=none", "-sort-chunk-size=0", "-chunk-unique=2", "-temp-dir=" + dir, path}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunRejectsUnknownBackend(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-backend=unknown", "names.txt"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
	if !strings.Contains(stderr.String(), "backend must be one of: memory, external, pebble") {
		t.Fatalf("stderr = %q, want backend error", stderr.String())
	}
	if !strings.Contains(stderr.String(), "Run 'namecount -help' for usage.") {
		t.Fatalf("stderr = %q, want usage hint", stderr.String())
	}
}

func TestRunHelpReturnsSuccess(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run([]string{"-help"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(stderr.String(), "Usage: namecount [flags] FILE") {
		t.Fatalf("stderr = %q, want usage", stderr.String())
	}
}
