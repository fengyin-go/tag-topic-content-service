package aliasqueue

type Queue struct { batches [][]string }

// Push 冻结提交那一刻的快照：复制入参切片，使队列持有独立数据。
// 这样调用方复用原切片准备下一批时，已入队的批次不受后续修改影响。
func (q *Queue) Push(aliases []string) {
	cp := make([]string, len(aliases))
	copy(cp, aliases)
	q.batches = append(q.batches, cp)
}
func (q *Queue) Pop() []string {
	if len(q.batches) == 0 { return nil }
	aliases := q.batches[0]
	q.batches = q.batches[1:]
	return aliases
}
