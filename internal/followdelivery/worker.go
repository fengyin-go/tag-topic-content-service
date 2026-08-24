package followdelivery

import "tagtopic/internal/followqueue"

type Worker struct { queue *followqueue.Queue; calls, active int }
func New(queue *followqueue.Queue) *Worker { return &Worker{queue: queue} }
func (w *Worker) Drain() {
	job, ok := w.queue.Pop()
	if !ok { return }
	w.active++
	for attempt := 0; attempt < 3; attempt++ { _ = job.TopicID; w.calls++ }
}
func (w *Worker) Stats() (int, int) { return w.calls, w.active }
