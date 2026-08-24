package store

import (
	"sync"

	"tagtopic/internal/model"
)

// MemoryStore 基于内存的 Store 实现，线程安全。
type MemoryStore struct {
	mu          sync.RWMutex
	topics      map[string]*model.Topic
	tags        map[string]*model.Tag
	contentTags map[string]*model.ContentTag
	follows     map[string]*model.Follow
}

// NewMemoryStore 构造空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		topics:      make(map[string]*model.Topic),
		tags:        make(map[string]*model.Tag),
		contentTags: make(map[string]*model.ContentTag),
		follows:     make(map[string]*model.Follow),
	}
}

var _ Store = (*MemoryStore)(nil)
