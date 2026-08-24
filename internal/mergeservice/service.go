package mergeservice

import (
	"tagtopic/internal/mergeevent"
	"tagtopic/internal/mergerepo"
)

type Service struct { repo *mergerepo.Store; events *mergeevent.Publisher }
func New(repo *mergerepo.Store, events *mergeevent.Publisher) *Service { return &Service{repo: repo, events: events} }
func (s *Service) Merge(source, target string) error {
	tx := s.repo.Begin()
	tx.Merge(source, target)
	if err := tx.Commit(); err != nil {
		// 提交失败：回滚并保留原错误，不发布任何事件。
		_ = tx.Rollback()
		return err
	}
	// 提交成功后才发布合并完成事件。
	s.events.Publish(source, target)
	return nil
}
