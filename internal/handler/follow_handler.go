package handler

import (
	"net/http"

	"tagtopic/pkg/httpx"
)

func (s *Server) registerFollowRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/follows", s.follow)
	mux.HandleFunc("GET /api/follows", s.listFollows)
	mux.HandleFunc("DELETE /api/follows", s.unfollow)
}

type followRequest struct {
	TopicID string `json:"topic_id"`
	UserID  string `json:"user_id"`
}

func (s *Server) follow(w http.ResponseWriter, r *http.Request) {
	var req followRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.Follow(req.TopicID, req.UserID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	// 关注成功后投递通知；传入请求 ctx，以便客户端断开/取消后投递及时收口。
	s.svc.NotifyFollow(r.Context(), f.TopicID)
	httpx.Created(w, f)
}

func (s *Server) listFollows(w http.ResponseWriter, r *http.Request) {
	topicID := r.URL.Query().Get("topic_id")
	userID := r.URL.Query().Get("user_id")
	if topicID != "" {
		httpx.OK(w, s.svc.ListFollowers(topicID))
		return
	}
	if userID != "" {
		httpx.OK(w, s.svc.ListFollowings(userID))
		return
	}
	httpx.OK(w, []interface{}{})
}

func (s *Server) unfollow(w http.ResponseWriter, r *http.Request) {
	topicID := r.URL.Query().Get("topic_id")
	userID := r.URL.Query().Get("user_id")
	if err := s.svc.Unfollow(topicID, userID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
