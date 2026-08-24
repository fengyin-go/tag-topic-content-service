package model

import (
	"strings"
	"time"
)

// 话题状态常量。
const (
	TopicOpen     = "open"
	TopicClosed   = "closed"
	TopicArchived = "archived"
)

// topicTransitions 定义话题合法状态流转。
var topicTransitions = map[string]map[string]bool{
	TopicOpen: {
		TopicClosed:   true,
		TopicArchived: true,
	},
	TopicClosed: {
		TopicArchived: true,
	},
}

// CanTransition 判断话题能否从 from 流转到 to。
func CanTransition(from, to string) bool {
	if m, ok := topicTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Topic 话题实体。
type Topic struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Validate 规范化并校验话题字段。
func (t *Topic) Validate() error {
	t.Title = strings.TrimSpace(t.Title)
	t.Slug = strings.TrimSpace(t.Slug)
	t.Description = strings.TrimSpace(t.Description)
	t.Category = strings.TrimSpace(t.Category)
	if t.Title == "" {
		return NewValidationError("title", "话题标题不能为空")
	}
	if t.Slug == "" {
		return NewValidationError("slug", "话题别名不能为空")
	}
	if t.Status == "" {
		t.Status = TopicOpen
	}
	if t.Status != TopicOpen && t.Status != TopicClosed && t.Status != TopicArchived {
		return NewValidationError("status", "话题状态不合法")
	}
	return nil
}

// TopicFilter 话题列表筛选条件。
type TopicFilter struct {
	Category string
	Status   string
	Keyword  string
}

// Match 判断话题是否命中筛选条件。
func (f TopicFilter) Match(t *Topic) bool {
	if f.Category != "" && t.Category != f.Category {
		return false
	}
	if f.Status != "" && t.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(t.Title), k) &&
			!strings.Contains(strings.ToLower(t.Slug), k) {
			return false
		}
	}
	return true
}
