package aliasqueue

type Queue struct { batches [][]string }
func (q *Queue) Push(aliases []string) { q.batches = append(q.batches, aliases) }
func (q *Queue) Pop() []string {
	if len(q.batches) == 0 { return nil }
	aliases := q.batches[0]
	q.batches = q.batches[1:]
	return aliases
}
