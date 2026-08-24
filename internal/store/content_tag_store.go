package store

import "tagtopic/internal/model"

func (s *MemoryStore) CreateContentTag(c *model.ContentTag) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.contentTags {
		if exist.ContentID == c.ContentID && exist.TagID == c.TagID {
			return ErrConflict
		}
	}
	s.contentTags[c.ID] = c
	return nil
}

func (s *MemoryStore) GetContentTag(id string) (*model.ContentTag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.contentTags[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListContentTagsByTag(tagID string) []*model.ContentTag {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ContentTag, 0)
	for _, c := range s.contentTags {
		if c.TagID == tagID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) ListContentTagsByContent(contentID string) []*model.ContentTag {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ContentTag, 0)
	for _, c := range s.contentTags {
		if c.ContentID == contentID {
			list = append(list, c)
		}
	}
	return list
}

func (s *MemoryStore) DeleteContentTag(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contentTags[id]; !ok {
		return ErrNotFound
	}
	delete(s.contentTags, id)
	return nil
}

func (s *MemoryStore) HasContentTag(contentID, tagID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, c := range s.contentTags {
		if c.ContentID == contentID && c.TagID == tagID {
			return true
		}
	}
	return false
}
