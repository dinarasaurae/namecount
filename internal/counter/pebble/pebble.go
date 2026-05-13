package pebble

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dinarasaurae/namecount/internal/core"

	cockroachpebble "github.com/cockroachdb/pebble"
)

type Options struct {
	FlushUniqueLimit int
	Path             string
	TempDir          string
}

type Store struct {
	db            *cockroachpebble.DB
	path          string
	removeOnClose bool
}

func Count(ctx context.Context, r io.Reader, opts Options) (*Store, error) {
	if ctx == nil {
		return nil, core.ErrNilContext
	}
	if opts.FlushUniqueLimit <= 0 {
		opts.FlushUniqueLimit = core.DefaultChunkUniqueLimit
	}

	store, err := openStore(opts.Path, opts.TempDir)
	if err != nil {
		return nil, err
	}

	if err := store.reset(); err != nil {
		return nil, errors.Join(err, store.Close())
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), core.MaxScannerTokenLen)

	counts := make(map[string]uint64)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return nil, errors.Join(ctx.Err(), store.Close())
		default:
		}

		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}

		counts[name]++
		if len(counts) >= opts.FlushUniqueLimit {
			if err := store.flush(counts); err != nil {
				return nil, errors.Join(err, store.Close())
			}
			counts = make(map[string]uint64)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, errors.Join(err, store.Close())
	}

	if len(counts) > 0 {
		if err := store.flush(counts); err != nil {
			return nil, errors.Join(err, store.Close())
		}
	}

	return store, nil
}

func openStore(path string, tempDir string) (*Store, error) {
	removeOnClose := false
	if path == "" {
		var err error
		path, err = os.MkdirTemp(tempDir, "namecount-pebble-*")
		if err != nil {
			return nil, err
		}
		removeOnClose = true
	} else if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, err
	}

	db, err := cockroachpebble.Open(path, &cockroachpebble.Options{})
	if err != nil {
		if removeOnClose {
			return nil, errors.Join(err, os.RemoveAll(path))
		}
		return nil, err
	}

	return &Store{
		db:            db,
		path:          path,
		removeOnClose: removeOnClose,
	}, nil
}

func (s *Store) reset() error {
	return s.db.DeleteRange([]byte{}, []byte{0xff}, cockroachpebble.Sync)
}

func (s *Store) flush(counts map[string]uint64) (err error) {
	batch := s.db.NewBatch()
	defer func() {
		err = errors.Join(err, batch.Close())
	}()

	for name, add := range counts {
		key := []byte(name)
		current, err := s.get(key)
		if err != nil {
			return err
		}

		next := make([]byte, 8)
		binary.BigEndian.PutUint64(next, current+add)
		if err := batch.Set(key, next, nil); err != nil {
			return err
		}
	}

	return batch.Commit(cockroachpebble.Sync)
}

func (s *Store) get(key []byte) (uint64, error) {
	value, closer, err := s.db.Get(key)
	if errors.Is(err, cockroachpebble.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	if len(value) != 8 {
		return 0, errors.Join(fmt.Errorf("invalid pebble counter value size: %d", len(value)), closer.Close())
	}

	count := binary.BigEndian.Uint64(value)
	return count, closer.Close()
}

func (s *Store) ForEach(ctx context.Context, fn func(core.Entry) error) error {
	iter, err := s.db.NewIter(nil)
	if err != nil {
		return err
	}
	closeIter := func(err error) error {
		return errors.Join(err, iter.Close())
	}

	for ok := iter.First(); ok; ok = iter.Next() {
		select {
		case <-ctx.Done():
			return closeIter(ctx.Err())
		default:
		}

		value, err := iter.ValueAndErr()
		if err != nil {
			return closeIter(err)
		}
		if len(value) != 8 {
			return closeIter(fmt.Errorf("invalid pebble counter value size: %d", len(value)))
		}

		if err := fn(core.Entry{
			Name:  string(iter.Key()),
			Count: binary.BigEndian.Uint64(value),
		}); err != nil {
			return closeIter(err)
		}
	}

	return iter.Close()
}

func (s *Store) Close() error {
	if s == nil {
		return nil
	}

	closeErr := s.db.Close()
	if s.removeOnClose {
		return errors.Join(closeErr, os.RemoveAll(s.path))
	}
	return closeErr
}
