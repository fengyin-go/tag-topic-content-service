package handler

import (
	"net/http"

	"tagtopic/pkg/httpx"
)

func (s *Server) registerContentTagRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/content-tags", s.attachTag)
	mux.HandleFunc("POST /api/content-tags/bulk", s.bulkAttachTags)
	mux.HandleFunc("DELETE /api/content-tags/{id}", s.detachTag)
	mux.HandleFunc("GET /api/content-tags/by-content/{contentID}", s.listTagsByContent)
	mux.HandleFunc("GET /api/content-tags/by-tag/{tagID}", s.listContentsByTag)
}

type attachTagRequest struct {
	ContentID   string `json:"content_id"`
	ContentType string `json:"content_type"`
	TagID       string `json:"tag_id"`
}

func (s *Server) attachTag(w http.ResponseWriter, r *http.Request) {
	var req attachTagRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.AttachTag(req.ContentID, req.ContentType, req.TagID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) detachTag(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DetachTag(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) listTagsByContent(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ListTagsByContent(r.PathValue("contentID")))
}

func (s *Server) listContentsByTag(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.ListContentsByTag(r.PathValue("tagID")))
}

type bulkAttachTagsRequest struct {
	ContentID   string   `json:"content_id"`
	ContentType string   `json:"content_type"`
	TagIDs      []string `json:"tag_ids"`
}

func (s *Server) bulkAttachTags(w http.ResponseWriter, r *http.Request) {
	var req bulkAttachTagsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	n, err := s.svc.BulkAttachTags(req.ContentID, req.ContentType, req.TagIDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]int{"attached": n})
}
