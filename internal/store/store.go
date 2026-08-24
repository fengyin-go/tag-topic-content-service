// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"tagtopic/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// 话题
	CreateTopic(t *model.Topic) error
	GetTopic(id string) (*model.Topic, error)
	GetTopicBySlug(slug string) (*model.Topic, error)
	ListTopics() []*model.Topic
	UpdateTopic(t *model.Topic) error
	DeleteTopic(id string) error

	// 标签
	CreateTag(t *model.Tag) error
	GetTag(id string) (*model.Tag, error)
	GetTagByName(name string) (*model.Tag, error)
	ListTags() []*model.Tag
	UpdateTag(t *model.Tag) error
	DeleteTag(id string) error
	AdjustTagUsage(tagID string, delta int) error

	// 内容-标签关联
	CreateContentTag(c *model.ContentTag) error
	GetContentTag(id string) (*model.ContentTag, error)
	ListContentTagsByTag(tagID string) []*model.ContentTag
	ListContentTagsByContent(contentID string) []*model.ContentTag
	DeleteContentTag(id string) error
	HasContentTag(contentID, tagID string) bool

	// 关注
	CreateFollow(f *model.Follow) error
	GetFollow(id string) (*model.Follow, error)
	ListFollowsByTopic(topicID string) []*model.Follow
	ListFollowsByUser(userID string) []*model.Follow
	DeleteFollow(id string) error
	HasFollow(topicID, userID string) bool
	CountFollowers(topicID string) int
}
