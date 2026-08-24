package model

import (
	"strings"
	"time"
)

// Tag 标签实体。
type Tag struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Color      string    `json:"color"`
	UsageCount int       `json:"usage_count"`
	CreatedAt  time.Time `json:"created_at"`
}

// Validate 规范化并校验标签字段。
func (t *Tag) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	t.Color = strings.TrimSpace(t.Color)
	if t.Name == "" {
		return NewValidationError("name", "标签名称不能为空")
	}
	if t.Color == "" {
		t.Color = "#333333"
	}
	if t.UsageCount < 0 {
		return NewValidationError("usage_count", "标签使用次数不能为负数")
	}
	return nil
}

// TagFilter 标签列表筛选条件。
type TagFilter struct {
	Keyword string
}

// Match 判断标签是否命中筛选条件。
func (f TagFilter) Match(t *Tag) bool {
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(t.Name), k) {
			return false
		}
	}
	return true
}
