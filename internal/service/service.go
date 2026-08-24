package service

import (
	"context"

	"tagtopic/internal/config"
	"tagtopic/internal/followdelivery"
	"tagtopic/internal/followqueue"
	"tagtopic/internal/store"
	"tagtopic/pkg/logger"
)

// Service 聚合业务逻辑，依赖 Store 与配置。
type Service struct {
	store  store.Store
	log    *logger.Logger
	cfg    *config.Config
	queue  *followqueue.Queue
	worker *followdelivery.Worker
}

// New 构造服务实例。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	q := &followqueue.Queue{}
	return &Service{
		store:  st,
		log:    log,
		cfg:    cfg,
		queue:  q,
		worker: followdelivery.New(q),
	}
}

// NotifyFollow 把关注通知任务入队并触发投递。
// ctx 必须来自触发关注的请求（r.Context()），这样客户端断开或取消关注后，
// worker 能在下一次重试前感知到 ctx 已取消而停止，不再继续通知、任务及时收口。
func (s *Service) NotifyFollow(ctx context.Context, topicID string) {
	s.queue.Enqueue(ctx, topicID)
	s.worker.Drain()
}
