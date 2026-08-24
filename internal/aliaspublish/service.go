package aliaspublish

import "tagtopic/internal/aliasqueue"

type Service struct { queue *aliasqueue.Queue }
func New(queue *aliasqueue.Queue) *Service { return &Service{queue: queue} }
func (s *Service) Schedule(aliases []string) { s.queue.Push(aliases) }
func (s *Service) Publish() []string { return s.queue.Pop() }
