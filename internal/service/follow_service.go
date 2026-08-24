package service

import (
	"time"

	"tagtopic/internal/model"
	"tagtopic/pkg/idgen"
)

// Follow 关注话题。
func (s *Service) Follow(topicID, userID string) (*model.Follow, error) {
	if _, err := s.store.GetTopic(topicID); err != nil {
		return nil, model.NewValidationError("topic_id", "话题不存在")
	}
	f := &model.Follow{
		ID:        idgen.Hex(),
		TopicID:   topicID,
		UserID:    userID,
		CreatedAt: time.Now(),
	}
	if err := f.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateFollow(f); err != nil {
		return nil, err
	}
	return f, nil
}

// Unfollow 取消关注话题。
func (s *Service) Unfollow(topicID, userID string) error {
	for _, f := range s.store.ListFollowsByTopic(topicID) {
		if f.UserID == userID {
			return s.store.DeleteFollow(f.ID)
		}
	}
	return model.NewValidationError("follow", "尚未关注该话题")
}

// ListFollowers 返回某话题的全部关注者。
func (s *Service) ListFollowers(topicID string) []*model.Follow {
	return s.store.ListFollowsByTopic(topicID)
}

// ListFollowings 返回某用户关注的全部话题。
func (s *Service) ListFollowings(userID string) []*model.Follow {
	return s.store.ListFollowsByUser(userID)
}

// IsFollowing 判断用户是否已关注话题。
func (s *Service) IsFollowing(topicID, userID string) bool {
	return s.store.HasFollow(topicID, userID)
}
