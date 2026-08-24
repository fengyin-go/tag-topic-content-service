// Package followdelivery 提供关注通知的投递 worker。
package followdelivery

import (
	"tagtopic/internal/followqueue"
)

// Worker 消费队列中的关注通知任务。
//
// active 记录尚未投递完成的任务数，任务结束（成功、失败或因请求取消而停止）
// 都会立即递减，避免在关闭等待期一直挂着未收口的任务。
type Worker struct {
	queue  *followqueue.Queue
	calls  int
	active int
}

// New 构造投递 worker，签名与历史调用保持兼容。
func New(queue *followqueue.Queue) *Worker { return &Worker{queue: queue} }

// maxAttempts 为单条任务的最大尝试次数。
const maxAttempts = 3

// Drain 从队列取出一条任务并投递。
//
// 请求取消的判定依赖 job.Ctx（由队列保留的请求上下文）：
// 当客户端断开 / 取消关注后 ctx 被取消，worker 在进入下一轮重试前即可感知，
// 不再继续投递。这样既避免取消后继续通知，也保证任务及时收口。
func (w *Worker) Drain() {
	job, ok := w.queue.Pop()
	if !ok {
		return
	}
	w.active++
	defer func() { w.active-- }()

	for attempt := 0; attempt < maxAttempts; attempt++ {
		// 进入本轮尝试前若请求已取消，立即停止——不再继续通知。
		if job.Ctx != nil && job.Ctx.Err() != nil {
			return
		}
		// 实际投递占位（执行通知发送）；此处仅统计尝试次数。
		w.calls++
	}
}

// Stats 返回累计尝试次数与当前未收口的任务数，签名与历史调用保持兼容。
func (w *Worker) Stats() (int, int) { return w.calls, w.active }
