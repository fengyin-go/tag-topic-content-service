package refresh

import (
	"context"
	"time"

	"tagtopic/internal/refreshctx"
)

type Manager struct { store *refreshctx.Store }
func New(store *refreshctx.Store) *Manager { return &Manager{store: store} }

func (m *Manager) Start(ctx context.Context) {
	bound := m.store.Bind(ctx)
	go func() {
		defer m.store.Finish()
		for {
			if !m.store.Attempt(bound) { return }
			time.Sleep(time.Millisecond)
		}
	}()
}
