package topicversion

type Topic struct { State string; Version int }
type Store struct { topic Topic }
func New() *Store { return &Store{topic: Topic{State: "open", Version: 1}} }
func (s *Store) Get() Topic { return s.topic }
func (s *Store) Apply(expected int, state string) bool {
	s.topic.State = state
	s.topic.Version = expected + 1
	return true
}
