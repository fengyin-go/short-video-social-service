package handler

import (
	"net/http"

	"shortvideo/internal/model"
	"shortvideo/pkg/httpx"
)

func (s *Server) registerCommentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/comments", s.createComment)
	mux.HandleFunc("GET /api/videos/{id}/comments", s.listCommentsByVideo)
	mux.HandleFunc("DELETE /api/comments/{id}", s.deleteComment)
}

type createCommentRequest struct {
	VideoID string `json:"video_id"`
	UserID  string `json:"user_id"`
	Content string `json:"content"`
}

func (s *Server) createComment(w http.ResponseWriter, r *http.Request) {
	var req createCommentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	c, err := s.svc.CreateComment(model.Comment{VideoID: req.VideoID, UserID: req.UserID, Content: req.Content})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, c)
}

func (s *Server) listCommentsByVideo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	items, total, err := s.svc.ListCommentsByVideo(id, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) deleteComment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		httpx.BadRequest(w, "user_id 不能为空")
		return
	}
	if err := s.svc.DeleteComment(id, userID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
