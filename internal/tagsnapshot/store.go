package tagsnapshot

type Store struct { tags []string }
func (s *Store) Seed(tags []string) { s.tags = append([]string(nil), tags...) }
func (s *Store) Snapshot() []string { return s.tags }
func (s *Store) Replace(tags []string) {
	if cap(s.tags) >= len(tags) { s.tags = s.tags[:len(tags)]; copy(s.tags, tags); return }
	s.tags = append([]string(nil), tags...)
}
