package store

import "tagtopic/internal/model"

func (s *MemoryStore) CreateFollow(f *model.Follow) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.follows {
		if exist.TopicID == f.TopicID && exist.UserID == f.UserID {
			return ErrConflict
		}
	}
	s.follows[f.ID] = f
	return nil
}

func (s *MemoryStore) GetFollow(id string) (*model.Follow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.follows[id]
	if !ok {
		return nil, ErrNotFound
	}
	return f, nil
}

func (s *MemoryStore) ListFollowsByTopic(topicID string) []*model.Follow {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Follow, 0)
	for _, f := range s.follows {
		if f.TopicID == topicID {
			list = append(list, f)
		}
	}
	return list
}

func (s *MemoryStore) ListFollowsByUser(userID string) []*model.Follow {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Follow, 0)
	for _, f := range s.follows {
		if f.UserID == userID {
			list = append(list, f)
		}
	}
	return list
}

func (s *MemoryStore) DeleteFollow(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.follows[id]; !ok {
		return ErrNotFound
	}
	delete(s.follows, id)
	return nil
}

func (s *MemoryStore) HasFollow(topicID, userID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, f := range s.follows {
		if f.TopicID == topicID && f.UserID == userID {
			return true
		}
	}
	return false
}

func (s *MemoryStore) CountFollowers(topicID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, f := range s.follows {
		if f.TopicID == topicID {
			n++
		}
	}
	return n
}
