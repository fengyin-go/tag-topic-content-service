package handler

import (
	"net/http"
	"strconv"

	"tagtopic/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/topics", s.statsTopics)
	mux.HandleFunc("GET /api/stats/top-followed", s.topFollowedTopics)
	mux.HandleFunc("GET /api/stats/content", s.statsContent)
}

func (s *Server) statsTopics(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsTopics())
}

func (s *Server) topFollowedTopics(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	httpx.OK(w, s.svc.TopFollowedTopics(n))
}

func (s *Server) statsContent(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.StatsContent())
}
