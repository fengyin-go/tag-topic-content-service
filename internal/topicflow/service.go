package topicflow

import "tagtopic/internal/topicversion"

type Service struct { store *topicversion.Store }
func New(store *topicversion.Store) *Service { return &Service{store: store} }
func (s *Service) ScheduleClose() func() bool {
	version := s.store.Get().Version
	return func() bool { return s.store.Apply(version, "closed") }
}
func (s *Service) Archive() bool {
	current := s.store.Get()
	return s.store.Apply(current.Version, "archived")
}
func (s *Service) Topic() topicversion.Topic { return s.store.Get() }
