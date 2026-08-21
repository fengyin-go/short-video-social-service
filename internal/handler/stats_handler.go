package handler

import (
	"net/http"
	"strconv"

	"shortvideo/pkg/httpx"
)

func (s *Server) registerStatsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/top-liked-videos", s.topLikedVideos)
	mux.HandleFunc("GET /api/stats/top-viewed-videos", s.topViewedVideos)
	mux.HandleFunc("GET /api/stats/category-stats", s.categoryStats)
	mux.HandleFunc("GET /api/stats/top-authors", s.topAuthors)
	mux.HandleFunc("GET /api/stats/overview", s.overview)
	mux.HandleFunc("GET /api/stats/author-videos", s.authorVideoStats)
	mux.HandleFunc("GET /api/stats/video-status", s.videoStatusStats)
	mux.HandleFunc("GET /api/users/{id}/stats", s.userStats)
}

func (s *Server) topLikedVideos(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n < 1 {
		n = 10
	}
	httpx.OK(w, s.svc.TopVideosByLikes(n))
}

func (s *Server) topViewedVideos(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n < 1 {
		n = 10
	}
	httpx.OK(w, s.svc.TopVideosByViews(n))
}

func (s *Server) categoryStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.CategoryStats())
}

func (s *Server) topAuthors(w http.ResponseWriter, r *http.Request) {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n < 1 {
		n = 10
	}
	httpx.OK(w, s.svc.TopAuthorsByFollowers(n))
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.Overview())
}

func (s *Server) authorVideoStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.AuthorVideoStats())
}

func (s *Server) videoStatusStats(w http.ResponseWriter, r *http.Request) {
	httpx.OK(w, s.svc.VideoStatusStats())
}

func (s *Server) userStats(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	httpx.OK(w, map[string]int{
		"followers": s.svc.FollowerCount(id),
		"following": s.svc.FollowingCount(id),
	})
}
