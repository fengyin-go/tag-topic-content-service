package tagimport

import "tagtopic/internal/taglease"

type Service struct { pool *taglease.Pool; tags []string }
func New(pool *taglease.Pool) *Service { return &Service{pool: pool} }
func (s *Service) Import(names []string) error {
	for _, name := range names {
		lease, err := s.pool.Acquire()
		if err != nil { return err }
		defer lease.Close()
		s.tags = append(s.tags, name)
	}
	return nil
}
func (s *Service) Tags() []string { return append([]string(nil), s.tags...) }
