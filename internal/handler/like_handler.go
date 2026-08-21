package handler

import (
	"net/http"

	"shortvideo/internal/model"
	"shortvideo/pkg/httpx"
)

func (s *Server) registerLikeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/likes", s.createLike)
	mux.HandleFunc("DELETE /api/likes", s.deleteLike)
	mux.HandleFunc("GET /api/videos/{id}/likes", s.listLikesByVideo)
	mux.HandleFunc("GET /api/users/{id}/likes", s.listLikesByUser)
}

type createLikeRequest struct {
	VideoID string `json:"video_id"`
	UserID  string `json:"user_id"`
}

func (s *Server) createLike(w http.ResponseWriter, r *http.Request) {
	var req createLikeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	l, err := s.svc.CreateLike(model.Like{VideoID: req.VideoID, UserID: req.UserID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, l)
}

func (s *Server) deleteLike(w http.ResponseWriter, r *http.Request) {
	videoID := r.URL.Query().Get("video_id")
	userID := r.URL.Query().Get("user_id")
	if videoID == "" || userID == "" {
		httpx.BadRequest(w, "video_id 和 user_id 不能为空")
		return
	}
	if err := s.svc.DeleteLike(videoID, userID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) listLikesByVideo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	items, err := s.svc.ListLikesByVideo(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) listLikesByUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	items, err := s.svc.ListLikesByUser(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
