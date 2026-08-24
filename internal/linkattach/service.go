package linkattach

import (
	"strings"
	"tagtopic/internal/linkrepo"
)

type Service struct { repo *linkrepo.Store }
func New(repo *linkrepo.Store) *Service { return &Service{repo: repo} }
func (s *Service) Attach(contentID, tagID string) error {
	for attempt := 0; attempt < 2; attempt++ {
		err := s.repo.Attach(contentID, tagID)
		if err == nil { return nil }
		if !strings.Contains(err.Error(), "temporary") { return err }
	}
	return nil
}
