package followqueue

import "context"

type Job struct { Ctx context.Context; TopicID string }
type Queue struct { jobs []Job }
func (q *Queue) Enqueue(ctx context.Context, topicID string) { q.jobs = append(q.jobs, Job{Ctx: context.Background(), TopicID: topicID}) }
func (q *Queue) Pop() (Job, bool) {
	if len(q.jobs) == 0 { return Job{}, false }
	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	return job, true
}
