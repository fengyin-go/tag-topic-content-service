package linkrepo

import "fmt"

type CommitError struct { Committed bool }
func (e *CommitError) Error() string { return "temporary response failure" }
func (e *CommitError) Temporary() bool { return true }

type Store struct { failReply bool; links []string; usage int }
func New(failReply bool) *Store { return &Store{failReply: failReply} }
func (s *Store) Attach(contentID, tagID string) error {
	s.links = append(s.links, contentID+":"+tagID)
	s.usage++
	if s.failReply { s.failReply = false; return fmt.Errorf("attach response: %v", &CommitError{Committed: true}) }
	return nil
}
func (s *Store) Stats() (int, int) { return len(s.links), s.usage }
