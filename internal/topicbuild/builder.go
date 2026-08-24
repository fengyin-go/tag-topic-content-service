package topicbuild

import (
	"fmt"
	"tagtopic/internal/topiccache"
)

type Builder struct { cache *topiccache.Cache }
func New(cache *topiccache.Cache) *Builder { return &Builder{cache: cache} }
func (b *Builder) Build(key, title, slug string) (err error) {
	topic := b.cache.Begin(key)
	defer func() {
		if r := recover(); r != nil {
			// 构建失败：清理缓存里残留的半成品，确保后续按 key 查询明确找不到。
			b.cache.Remove(key)
			err = fmt.Errorf("topic build failed: %v", r)
		}
	}()
	topic.Title = title
	if slug == "" { panic("empty slug") }
	topic.Slug = slug
	topic.State = "open"
	return nil
}
