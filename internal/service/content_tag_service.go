package service

import (
	"time"

	"tagtopic/internal/model"
	"tagtopic/pkg/idgen"
)

// AttachTag 为内容打标签，并累加标签使用次数。
func (s *Service) AttachTag(contentID, contentType, tagID string) (*model.ContentTag, error) {
	if _, err := s.store.GetTag(tagID); err != nil {
		return nil, model.NewValidationError("tag_id", "标签不存在")
	}
	c := &model.ContentTag{
		ID:          idgen.Hex(),
		ContentID:   contentID,
		ContentType: contentType,
		TagID:       tagID,
		CreatedAt:   time.Now(),
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateContentTag(c); err != nil {
		return nil, err
	}
	_ = s.store.AdjustTagUsage(tagID, 1)
	return c, nil
}

// DetachTag 解除内容与标签的关联，并递减标签使用次数。
func (s *Service) DetachTag(id string) error {
	c, err := s.store.GetContentTag(id)
	if err != nil {
		return err
	}
	if err := s.store.DeleteContentTag(id); err != nil {
		return err
	}
	_ = s.store.AdjustTagUsage(c.TagID, -1)
	return nil
}

// ListTagsByContent 返回某内容关联的全部标签。
func (s *Service) ListTagsByContent(contentID string) []*model.Tag {
	links := s.store.ListContentTagsByContent(contentID)
	tags := make([]*model.Tag, 0, len(links))
	for _, link := range links {
		if t, err := s.store.GetTag(link.TagID); err == nil {
			tags = append(tags, t)
		}
	}
	return tags
}

// ListContentsByTag 返回某标签关联的全部内容 ID。
func (s *Service) ListContentsByTag(tagID string) []*model.ContentTag {
	return s.store.ListContentTagsByTag(tagID)
}

// BulkAttachTags 批量为内容打多个标签，跳过重复，返回成功数量。
func (s *Service) BulkAttachTags(contentID, contentType string, tagIDs []string) (int, error) {
	seen := make(map[string]bool)
	attached := 0
	for _, tagID := range tagIDs {
		if tagID == "" || seen[tagID] {
			continue
		}
		seen[tagID] = true
		if s.store.HasContentTag(contentID, tagID) {
			continue
		}
		if _, err := s.AttachTag(contentID, contentType, tagID); err != nil {
			return attached, err
		}
		attached++
	}
	return attached, nil
}
