package handler

import (
	"net/http"

	"shortvideo/internal/model"
	"shortvideo/pkg/httpx"
)

func (s *Server) registerFollowRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/follows", s.follow)
	mux.HandleFunc("DELETE /api/follows", s.unfollow)
	mux.HandleFunc("GET /api/users/{id}/followers", s.listFollowers)
	mux.HandleFunc("GET /api/users/{id}/following", s.listFollowing)
}

type followRequest struct {
	FollowerID  string `json:"follower_id"`
	FollowingID string `json:"following_id"`
}

func (s *Server) follow(w http.ResponseWriter, r *http.Request) {
	var req followRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.Follow(model.Follow{FollowerID: req.FollowerID, FollowingID: req.FollowingID})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, f)
}

func (s *Server) unfollow(w http.ResponseWriter, r *http.Request) {
	followerID := r.URL.Query().Get("follower_id")
	followingID := r.URL.Query().Get("following_id")
	if followerID == "" || followingID == "" {
		httpx.BadRequest(w, "follower_id 和 following_id 不能为空")
		return
	}
	if err := s.svc.Unfollow(followerID, followingID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) listFollowers(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	items, err := s.svc.ListFollowers(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}

func (s *Server) listFollowing(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	items, err := s.svc.ListFollowing(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, items)
}
