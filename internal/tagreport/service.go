package tagreport

import "tagtopic/internal/tagsnapshot"

type Service struct { store *tagsnapshot.Store; pending []string }
func New(store *tagsnapshot.Store) *Service { return &Service{store: store} }
func (s *Service) Enqueue() { s.pending = s.store.Snapshot() }
func (s *Service) Flush() []string { return append([]string(nil), s.pending...) }
