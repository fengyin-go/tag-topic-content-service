package refreshctx

import (
	"context"
	"sync"
)

type Store struct {
	mu sync.Mutex
	calls int
	active int
}

func (s *Store) Bind(ctx context.Context) context.Context {
	s.mu.Lock()
	s.active++
	s.mu.Unlock()
	return context.Background()
}

func (s *Store) Attempt(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	default:
		s.mu.Lock()
		s.calls++
		s.mu.Unlock()
		return true
	}
}

func (s *Store) Finish() { s.mu.Lock(); s.active--; s.mu.Unlock() }
func (s *Store) Counts() (int, int) { s.mu.Lock(); defer s.mu.Unlock(); return s.calls, s.active }
