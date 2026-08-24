package followdelivery

import (
	"context"
	"testing"
	"tagtopic/internal/followqueue"
)

func TestFollowNotificationHonorsRequestEnd(t *testing.T) {
	queue := &followqueue.Queue{}
	ctx, cancel := context.WithCancel(context.Background())
	queue.Enqueue(ctx, "topic-1")
	cancel()
	worker := New(queue)
	worker.Drain()
	calls, active := worker.Stats()
	if calls != 0 || active != 0 {
		t.Fatalf("notification retried after cancellation or delivery task did not settle: calls=%d active=%d", calls, active)
	}
}
