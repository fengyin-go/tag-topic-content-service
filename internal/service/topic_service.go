package service

import (
	"sort"
	"time"

	"tagtopic/internal/model"
	"tagtopic/pkg/idgen"
	"tagtopic/pkg/slug"
)

// CreateTopic 创建话题，别名缺省时由标题自动生成。
func (s *Service) CreateTopic(input model.Topic) (*model.Topic, error) {
	if input.Slug == "" {
		input.Slug = slug.Slugify(input.Title)
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	t := &model.Topic{
		ID:          idgen.Hex(),
		Title:       input.Title,
		Slug:        input.Slug,
		Description: input.Description,
		Category:    input.Category,
		Status:      input.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.store.CreateTopic(t); err != nil {
		return nil, err
	}
	return t, nil
}

// GetTopic 按 ID 获取话题。
func (s *Service) GetTopic(id string) (*model.Topic, error) {
	return s.store.GetTopic(id)
}

// GetTopicBySlug 按别名获取话题。
func (s *Service) GetTopicBySlug(slugStr string) (*model.Topic, error) {
	return s.store.GetTopicBySlug(slugStr)
}

// RelatedTopics 返回同分类下的其他话题（按最近更新排序）。
func (s *Service) RelatedTopics(id string, n int) []*model.Topic {
	if n <= 0 {
		n = 5
	}
	target, err := s.store.GetTopic(id)
	if err != nil {
		return []*model.Topic{}
	}
	all := s.store.ListTopics()
	related := make([]*model.Topic, 0)
	for _, t := range all {
		if t.ID == id {
			continue
		}
		if target.Category != "" && t.Category == target.Category {
			related = append(related, t)
		}
	}
	sort.Slice(related, func(i, j int) bool {
		return related[i].UpdatedAt.After(related[j].UpdatedAt)
	})
	if len(related) > n {
		related = related[:n]
	}
	return related
}

// ListTopics 按筛选条件分页查询话题。
func (s *Service) ListTopics(filter model.TopicFilter, page, size int) ([]*model.Topic, int, error) {
	all := s.store.ListTopics()
	matched := make([]*model.Topic, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Topic{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateTopic 更新话题可编辑字段。
func (s *Service) UpdateTopic(id string, input model.Topic) (*model.Topic, error) {
	existing, err := s.store.GetTopic(id)
	if err != nil {
		return nil, err
	}
	existing.Title = input.Title
	existing.Slug = input.Slug
	existing.Description = input.Description
	existing.Category = input.Category
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTopic(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// ChangeTopicStatus 按状态机流转话题状态。
func (s *Service) ChangeTopicStatus(id, to string) (*model.Topic, error) {
	existing, err := s.store.GetTopic(id)
	if err != nil {
		return nil, err
	}
	if to != model.TopicOpen && to != model.TopicClosed && to != model.TopicArchived {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	if !model.CanTransition(existing.Status, to) {
		return nil, model.NewValidationError("status", "不允许从 "+existing.Status+" 流转到 "+to)
	}
	existing.Status = to
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateTopic(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteTopic 删除话题，若存在关注者则拒绝。
func (s *Service) DeleteTopic(id string) error {
	if _, err := s.store.GetTopic(id); err != nil {
		return err
	}
	if s.store.CountFollowers(id) > 0 {
		return model.NewValidationError("topic", "话题存在关注者，无法删除")
	}
	return s.store.DeleteTopic(id)
}

// FollowCount 返回话题关注者数量。
func (s *Service) FollowCount(topicID string) int {
	return s.store.CountFollowers(topicID)
}
