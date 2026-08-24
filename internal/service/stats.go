package service

import (
	"sort"

	"tagtopic/internal/model"
)

// TopicStats 话题维度的统计。
type TopicStats struct {
	Total        int            `json:"total"`
	ByStatus     map[string]int `json:"by_status"`
	TotalFollows int            `json:"total_follows"`
}

// StatsTopics 返回话题总数、按状态分布与关注总量。
func (s *Service) StatsTopics() TopicStats {
	topics := s.store.ListTopics()
	stats := TopicStats{
		Total:        len(topics),
		ByStatus:     make(map[string]int),
		TotalFollows: 0,
	}
	for _, t := range topics {
		stats.ByStatus[t.Status]++
		stats.TotalFollows += s.store.CountFollowers(t.ID)
	}
	return stats
}

// TopicFollowCount 话题关注数排行。
type TopicFollowCount struct {
	Topic *model.Topic `json:"topic"`
	Count int          `json:"count"`
}

// TopFollowedTopics 返回关注数最高的 N 个话题。
func (s *Service) TopFollowedTopics(n int) []TopicFollowCount {
	if n <= 0 {
		n = 10
	}
	topics := s.store.ListTopics()
	list := make([]TopicFollowCount, 0, len(topics))
	for _, t := range topics {
		list = append(list, TopicFollowCount{Topic: t, Count: s.store.CountFollowers(t.ID)})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Count > list[j].Count
	})
	if len(list) > n {
		list = list[:n]
	}
	return list
}

// ContentStats 内容标签维度的统计。
type ContentStats struct {
	DistinctContent int     `json:"distinct_content"`
	TotalLinks      int     `json:"total_links"`
	TotalTags       int     `json:"total_tags"`
	AvgTagsPerItem  float64 `json:"avg_tags_per_item"`
}

// StatsContent 统计内容标签关联情况。
func (s *Service) StatsContent() ContentStats {
	contentSet := make(map[string]bool)
	totalLinks := 0
	for _, t := range s.store.ListTags() {
		for _, c := range s.store.ListContentTagsByTag(t.ID) {
			contentSet[c.ContentID] = true
			totalLinks++
		}
	}
	avg := 0.0
	if len(contentSet) > 0 {
		avg = float64(totalLinks) / float64(len(contentSet))
	}
	return ContentStats{
		DistinctContent: len(contentSet),
		TotalLinks:      totalLinks,
		TotalTags:       len(s.store.ListTags()),
		AvgTagsPerItem:  avg,
	}
}
