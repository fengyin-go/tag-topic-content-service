package topicbuild

import (
	"testing"
	"tagtopic/internal/topiccache"
)

func TestTopicBuildErrorLeavesCacheEmpty(t *testing.T) {
	cache := topiccache.New()
	builder := New(cache)
	err := builder.Build("topic-1", "Go runtime", "")
	topic, found := cache.Get("topic-1")
	if err == nil || found || topic != nil {
		t.Fatalf("failed build did not return an error or partial topic remained in cache: err=%v found=%v topic=%+v", err, found, topic)
	}
}
