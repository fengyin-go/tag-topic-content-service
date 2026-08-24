package mergeservice

import (
	"errors"
	"testing"
	"tagtopic/internal/mergeevent"
	"tagtopic/internal/mergerepo"
)

func TestMergeCommitFailureIsAtomic(t *testing.T) {
	repo := mergerepo.New([]string{"source", "target"}, true)
	events := &mergeevent.Publisher{}
	err := New(repo, events).Merge("source", "target")
	if !errors.Is(err, mergerepo.ErrCommit) || !repo.Has("source") || events.Count() != 0 {
		t.Fatalf("commit error was swallowed, source tag disappeared after failed commit, or success event was published before commit: err=%v source=%v events=%d", err, repo.Has("source"), events.Count())
	}
}
