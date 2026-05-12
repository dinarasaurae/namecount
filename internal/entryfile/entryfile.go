package entryfile

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/dinarasaurae/namecount/internal/core"
)

type File struct {
	Path          string
	RemoveOnClose bool
}

func (f *File) ForEach(ctx context.Context, fn func(core.Entry) error) error {
	file, err := os.Open(f.Path)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()

	reader := bufio.NewReader(file)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		entry, err := ReadEntry(reader)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := fn(entry); err != nil {
			return err
		}
	}
}

func (f *File) Close() error {
	if f == nil || !f.RemoveOnClose {
		return nil
	}
	return os.Remove(f.Path)
}

func WriteEntry(w io.Writer, entry core.Entry) error {
	name := base64.StdEncoding.EncodeToString([]byte(entry.Name))
	_, err := io.WriteString(w, name+"\t"+strconv.FormatUint(entry.Count, 10)+"\n")
	return err
}

func ReadEntry(r *bufio.Reader) (core.Entry, error) {
	line, err := r.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && line != "") {
		return core.Entry{}, err
	}

	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")

	nameValue, countValue, ok := strings.Cut(line, "\t")
	if !ok {
		return core.Entry{}, errors.New("invalid entry line")
	}

	nameBytes, err := base64.StdEncoding.DecodeString(nameValue)
	if err != nil {
		return core.Entry{}, err
	}

	count, err := strconv.ParseUint(countValue, 10, 64)
	if err != nil {
		return core.Entry{}, err
	}

	return core.Entry{Name: string(nameBytes), Count: count}, nil
}

func WriteChunk(tempDir string, pattern string, entries []core.Entry) (_ string, retErr error) {
	file, err := os.CreateTemp(tempDir, pattern)
	if err != nil {
		return "", err
	}
	closed := false
	closeFile := func() error {
		if closed {
			return nil
		}
		closed = true
		return file.Close()
	}
	defer func() {
		if retErr != nil {
			retErr = errors.Join(retErr, closeFile(), os.Remove(file.Name()))
		}
	}()

	writer := bufio.NewWriter(file)
	for _, entry := range entries {
		if err := WriteEntry(writer, entry); err != nil {
			return "", err
		}
	}
	if err := writer.Flush(); err != nil {
		return "", err
	}
	if err := closeFile(); err != nil {
		return "", err
	}

	return file.Name(), nil
}

type Reader struct {
	File   *os.File
	Reader *bufio.Reader
	Entry  core.Entry
}

func OpenReaders(paths []string) ([]*Reader, error) {
	readers := make([]*Reader, 0, len(paths))
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			CloseReaders(readers)
			return nil, err
		}
		readers = append(readers, &Reader{
			File:   file,
			Reader: bufio.NewReader(file),
		})
	}
	return readers, nil
}

func CloseReaders(readers []*Reader) {
	for _, reader := range readers {
		_ = reader.File.Close()
	}
}

func (r *Reader) Next() (bool, error) {
	entry, err := ReadEntry(r.Reader)
	if err == nil {
		r.Entry = entry
		return true, nil
	}
	if err == io.EOF {
		return false, nil
	}
	return false, err
}
