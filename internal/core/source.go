package core

import "context"

type EntrySource interface {
	ForEach(context.Context, func(Entry) error) error
}

type MapSource map[string]uint64

func (s MapSource) ForEach(ctx context.Context, fn func(Entry) error) error {
	for name, count := range s {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := fn(Entry{Name: name, Count: count}); err != nil {
			return err
		}
	}
	return nil
}
