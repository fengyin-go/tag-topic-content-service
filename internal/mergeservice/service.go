package mergeservice

import (
	"tagtopic/internal/mergeevent"
	"tagtopic/internal/mergerepo"
)

type Service struct { repo *mergerepo.Store; events *mergeevent.Publisher }
func New(repo *mergerepo.Store, events *mergeevent.Publisher) *Service { return &Service{repo: repo, events: events} }
func (s *Service) Merge(source, target string) (err error) {
	tx := s.repo.Begin()
	defer func() { err = tx.Rollback() }()
	tx.Merge(source, target)
	s.events.Publish(source, target)
	return tx.Commit()
}
