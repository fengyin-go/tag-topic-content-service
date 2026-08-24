package model

import (
	"strings"
	"time"
)

// ContentTag 内容与标签的关联实体。
type ContentTag struct {
	ID          string    `json:"id"`
	ContentID   string    `json:"content_id"`
	ContentType string    `json:"content_type"`
	TagID       string    `json:"tag_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// Validate 规范化并校验关联字段。
func (c *ContentTag) Validate() error {
	c.ContentID = strings.TrimSpace(c.ContentID)
	c.ContentType = strings.TrimSpace(c.ContentType)
	c.TagID = strings.TrimSpace(c.TagID)
	if c.ContentID == "" {
		return NewValidationError("content_id", "内容 ID 不能为空")
	}
	if c.ContentType == "" {
		return NewValidationError("content_type", "内容类型不能为空")
	}
	if c.TagID == "" {
		return NewValidationError("tag_id", "标签 ID 不能为空")
	}
	return nil
}
