// Package followqueue 提供关注通知任务的内存队列。
package followqueue

import (
	"context"
	"sync"
)

// Job 是一条通知任务，携带触发关注时的请求上下文，以便在请求取消后及时收口。
type Job struct {
	Ctx     context.Context
	TopicID string
}

// Queue 是一个线程安全的内存队列。
type Queue struct {
	mu   sync.Mutex
	jobs []Job
}

// Enqueue 把任务追加到队列尾部。
// 注意：必须保留传入的 ctx，下游 worker 据此感知请求取消；
// 不可替换为 context.Background()，否则取消关注后通知仍会继续重试。
func (q *Queue) Enqueue(ctx context.Context, topicID string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, Job{Ctx: ctx, TopicID: topicID})
}

// Pop 取出队首任务，队列为空时返回 ok=false。
func (q *Queue) Pop() (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.jobs) == 0 {
		return Job{}, false
	}
	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	return job, true
}
