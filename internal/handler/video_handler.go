package handler

import (
	"net/http"

	"shortvideo/internal/model"
	"shortvideo/pkg/httpx"
)

func (s *Server) registerVideoRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/videos", s.createVideo)
	mux.HandleFunc("GET /api/videos", s.listVideos)
	mux.HandleFunc("GET /api/videos/{id}", s.getVideo)
	mux.HandleFunc("PUT /api/videos/{id}", s.updateVideo)
	mux.HandleFunc("DELETE /api/videos/{id}", s.deleteVideo)
	mux.HandleFunc("POST /api/videos/{id}/views", s.incrementViews)
	mux.HandleFunc("POST /api/videos/{id}/status", s.transitionVideoStatus)
	mux.HandleFunc("POST /api/videos/batch-status", s.batchUpdateVideoStatus)
}

type createVideoRequest struct {
	AuthorID    string `json:"author_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Cover       string `json:"cover"`
	Duration    int    `json:"duration"`
	Category    string `json:"category"`
	Status      string `json:"status"`
}

func (s *Server) createVideo(w http.ResponseWriter, r *http.Request) {
	var req createVideoRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.CreateVideo(model.Video{AuthorID: req.AuthorID, Title: req.Title, Description: req.Description, URL: req.URL, Cover: req.Cover, Duration: req.Duration, Category: req.Category, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, v)
}

func (s *Server) listVideos(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.VideoFilter{
		Category: r.URL.Query().Get("category"),
		AuthorID: r.URL.Query().Get("author_id"),
		Status:   r.URL.Query().Get("status"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListVideos(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getVideo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	v, err := s.svc.GetVideo(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

type updateVideoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Cover       string `json:"cover"`
	Duration    int    `json:"duration"`
	Category    string `json:"category"`
	Status      string `json:"status"`
}

func (s *Server) updateVideo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateVideoRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.UpdateVideo(id, model.Video{Title: req.Title, Description: req.Description, URL: req.URL, Cover: req.Cover, Duration: req.Duration, Category: req.Category, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

func (s *Server) deleteVideo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteVideo(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) incrementViews(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	v, err := s.svc.IncrementVideoViews(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

type transitionStatusRequest struct {
	Status string `json:"status"`
}

func (s *Server) transitionVideoStatus(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	v, err := s.svc.TransitionVideoStatus(id, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, v)
}

type batchStatusRequest struct {
	IDs    []string `json:"ids"`
	Status string   `json:"status"`
}

func (s *Server) batchUpdateVideoStatus(w http.ResponseWriter, r *http.Request) {
	var req batchStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	count, err := s.svc.BatchUpdateVideoStatus(req.IDs, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, map[string]interface{}{"updated": count})
}
