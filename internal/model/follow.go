package model

import (
	"strings"
	"time"
)

// Follow 用户对话题的关注（订阅）实体。
type Follow struct {
	ID        string    `json:"id"`
	TopicID   string    `json:"topic_id"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Validate 规范化并校验关注字段。
func (f *Follow) Validate() error {
	f.TopicID = strings.TrimSpace(f.TopicID)
	f.UserID = strings.TrimSpace(f.UserID)
	if f.TopicID == "" {
		return NewValidationError("topic_id", "话题 ID 不能为空")
	}
	if f.UserID == "" {
		return NewValidationError("user_id", "用户 ID 不能为空")
	}
	return nil
}
