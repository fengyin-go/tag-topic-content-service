package service

import (
	"sort"
	"time"

	"tagtopic/internal/model"
	"tagtopic/pkg/idgen"
)

// CreateTag 创建标签。
func (s *Service) CreateTag(input model.Tag) (*model.Tag, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	t := &model.Tag{
		ID:         idgen.Hex(),
		Name:       input.Name,
		Color:      input.Color,
		UsageCount: 0,
		CreatedAt:  time.Now(),
	}
	if err := s.store.CreateTag(t); err != nil {
		return nil, err
	}
	return t, nil
}

// GetTag 按 ID 获取标签。
func (s *Service) GetTag(id string) (*model.Tag, error) {
	return s.store.GetTag(id)
}

// ListTags 按关键词筛选分页查询标签，按使用次数降序。
func (s *Service) ListTags(filter model.TagFilter, page, size int) ([]*model.Tag, int, error) {
	all := s.store.ListTags()
	matched := make([]*model.Tag, 0, len(all))
	for _, t := range all {
		if filter.Match(t) {
			matched = append(matched, t)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].UsageCount != matched[j].UsageCount {
			return matched[i].UsageCount > matched[j].UsageCount
		}
		return matched[i].Name < matched[j].Name
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Tag{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateTag 更新标签名称与颜色。
func (s *Service) UpdateTag(id string, input model.Tag) (*model.Tag, error) {
	existing, err := s.store.GetTag(id)
	if err != nil {
		return nil, err
	}
	existing.Name = input.Name
	existing.Color = input.Color
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTag(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteTag 删除标签并清理其全部内容关联。
func (s *Service) DeleteTag(id string) error {
	if _, err := s.store.GetTag(id); err != nil {
		return err
	}
	for _, c := range s.store.ListContentTagsByTag(id) {
		_ = s.store.DeleteContentTag(c.ID)
	}
	return s.store.DeleteTag(id)
}

// TopTags 返回使用次数最高的 N 个标签。
func (s *Service) TopTags(n int) []*model.Tag {
	if n <= 0 {
		n = 10
	}
	all := s.store.ListTags()
	sort.Slice(all, func(i, j int) bool {
		return all[i].UsageCount > all[j].UsageCount
	})
	if len(all) > n {
		all = all[:n]
	}
	return all
}

// MergeTags 将源标签的全部内容关联迁移到目标标签后删除源标签。
func (s *Service) MergeTags(sourceID, targetID string) (*model.Tag, error) {
	if sourceID == targetID {
		return nil, model.NewValidationError("target_id", "源标签与目标标签不能相同")
	}
	if _, err := s.store.GetTag(sourceID); err != nil {
		return nil, err
	}
	if _, err := s.store.GetTag(targetID); err != nil {
		return nil, err
	}
	for _, link := range s.store.ListContentTagsByTag(sourceID) {
		if s.store.HasContentTag(link.ContentID, targetID) {
			// 目标已关联同一内容，仅解除源侧冗余关联
			_ = s.store.DeleteContentTag(link.ID)
			continue
		}
		_ = s.store.DeleteContentTag(link.ID)
		relocated := &model.ContentTag{
			ID:          idgen.Hex(),
			ContentID:   link.ContentID,
			ContentType: link.ContentType,
			TagID:       targetID,
			CreatedAt:   link.CreatedAt,
		}
		if err := s.store.CreateContentTag(relocated); err == nil {
			_ = s.store.AdjustTagUsage(targetID, 1)
		}
	}
	if err := s.store.DeleteTag(sourceID); err != nil {
		return nil, err
	}
	return s.store.GetTag(targetID)
}

// TagCloudItem 标签云条目，含相对权重。
type TagCloudItem struct {
	Tag    *model.Tag `json:"tag"`
	Weight int        `json:"weight"`
}

// TagCloud 返回全部标签及其相对权重（按最大使用次数归一化到 1-5 档）。
func (s *Service) TagCloud() []TagCloudItem {
	tags := s.store.ListTags()
	if len(tags) == 0 {
		return []TagCloudItem{}
	}
	max := 0
	for _, t := range tags {
		if t.UsageCount > max {
			max = t.UsageCount
		}
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].UsageCount != tags[j].UsageCount {
			return tags[i].UsageCount > tags[j].UsageCount
		}
		return tags[i].Name < tags[j].Name
	})
	items := make([]TagCloudItem, 0, len(tags))
	for _, t := range tags {
		weight := 1
		if max > 0 {
			weight = int(float64(t.UsageCount)/float64(max)*4) + 1
		}
		items = append(items, TagCloudItem{Tag: t, Weight: weight})
	}
	return items
}
