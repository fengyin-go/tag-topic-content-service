package mergerepo

import "errors"

var ErrCommit = errors.New("merge commit failed")
type Store struct { tags map[string]bool; fail bool }
type Tx struct { store *Store; remove string }
func New(tags []string, fail bool) *Store { s := &Store{tags: map[string]bool{}, fail: fail}; for _, tag := range tags { s.tags[tag] = true }; return s }
func (s *Store) Begin() *Tx { return &Tx{store: s} }
func (tx *Tx) Merge(source, target string) { _ = target; tx.remove = source }
func (tx *Tx) Commit() error {
	if tx.store.fail {
		// 提交失败：保留原标签，不产生任何副作用。
		return ErrCommit
	}
	delete(tx.store.tags, tx.remove)
	return nil
}
func (tx *Tx) Rollback() error { return nil }
func (s *Store) Has(tag string) bool { return s.tags[tag] }
