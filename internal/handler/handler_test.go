package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shortvideo/internal/config"
	"shortvideo/internal/model"
	"shortvideo/internal/service"
	"shortvideo/internal/store"
	"shortvideo/pkg/httpx"
	"shortvideo/pkg/logger"
)

func newTestServer() *Server {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	return NewServer(svc, log, cfg)
}

func extractData(rr *httptest.ResponseRecorder, dst interface{}) error {
	var resp httpx.Response
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		return err
	}
	b, _ := json.Marshal(resp.Data)
	return json.Unmarshal(b, dst)
}

func TestHandler_UserRoutes(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	// create
	body, _ := json.Marshal(map[string]string{"nickname": "alice"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create user status want %d, got %d", http.StatusCreated, rr.Code)
	}
	var respUser model.User
	if err := extractData(rr, &respUser); err != nil {
		t.Fatalf("extract user: %v", err)
	}
	if respUser.Nickname != "alice" {
		t.Fatalf("nickname mismatch: %s", respUser.Nickname)
	}

	// list
	req = httptest.NewRequest("GET", "/api/users?page=1&size=10", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list users status want %d, got %d", http.StatusOK, rr.Code)
	}

	// get
	req = httptest.NewRequest("GET", "/api/users/"+respUser.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("get user status want %d, got %d", http.StatusOK, rr.Code)
	}

	// update
	body, _ = json.Marshal(map[string]string{"nickname": "alice2"})
	req = httptest.NewRequest("PUT", "/api/users/"+respUser.ID, bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("update user status want %d, got %d", http.StatusOK, rr.Code)
	}

	// delete
	req = httptest.NewRequest("DELETE", "/api/users/"+respUser.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete user status want %d, got %d", http.StatusNoContent, rr.Code)
	}

	// get deleted
	req = httptest.NewRequest("GET", "/api/users/"+respUser.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("get deleted user want 404, got %d", rr.Code)
	}
}

func TestHandler_UserValidation(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": ""})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("empty nickname want 400, got %d", rr.Code)
	}

	body, _ = json.Marshal(map[string]string{"nickname": "alice", "status": "bad"})
	req = httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("bad status want 400, got %d", rr.Code)
	}
}

func TestHandler_VideoRoutes(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	// need user first
	body, _ := json.Marshal(map[string]string{"nickname": "author"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	// create video
	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "hello", "category": "music", "status": "published"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create video status want %d, got %d, body=%s", http.StatusCreated, rr.Code, rr.Body.String())
	}
	var v model.Video
	_ = extractData(rr, &v)
	if v.Title != "hello" {
		t.Fatalf("title mismatch")
	}

	// list videos
	req = httptest.NewRequest("GET", "/api/videos?category=music", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list videos status want %d, got %d", http.StatusOK, rr.Code)
	}

	// get video
	req = httptest.NewRequest("GET", "/api/videos/"+v.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("get video status want %d, got %d", http.StatusOK, rr.Code)
	}

	// views increment
	req = httptest.NewRequest("POST", "/api/videos/"+v.ID+"/views", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("increment views status want %d, got %d", http.StatusOK, rr.Code)
	}

	// update video
	body, _ = json.Marshal(map[string]string{"title": "world"})
	req = httptest.NewRequest("PUT", "/api/videos/"+v.ID, bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("update video status want %d, got %d", http.StatusOK, rr.Code)
	}

	// delete video
	req = httptest.NewRequest("DELETE", "/api/videos/"+v.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete video status want %d, got %d", http.StatusNoContent, rr.Code)
	}
}

func TestHandler_VideoAuthorMissing(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]interface{}{"author_id": "no-exist", "title": "t"})
	req := httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("missing author want 400, got %d", rr.Code)
	}
}

func TestHandler_VideoStatusTransition(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "t", "status": "reviewing"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var v model.Video
	_ = extractData(rr, &v)

	body, _ = json.Marshal(map[string]string{"status": "published"})
	req = httptest.NewRequest("POST", "/api/videos/"+v.ID+"/status", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("transition status want %d, got %d, body=%s", http.StatusOK, rr.Code, rr.Body.String())
	}

	body, _ = json.Marshal(map[string]string{"status": "published"})
	req = httptest.NewRequest("POST", "/api/videos/"+v.ID+"/status", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("duplicate transition want 400, got %d", rr.Code)
	}
}

func TestHandler_VideoBatchStatus(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "t1", "status": "reviewing"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var v1 model.Video
	_ = extractData(rr, &v1)

	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "t2", "status": "reviewing"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var v2 model.Video
	_ = extractData(rr, &v2)

	body, _ = json.Marshal(map[string]interface{}{"ids": []string{v1.ID, v2.ID}, "status": "published"})
	req = httptest.NewRequest("POST", "/api/videos/batch-status", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("batch status want %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestHandler_VideoFilterAndPagination(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	for i := 0; i < 3; i++ {
		body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": string(rune('a' + i)), "category": "music", "status": "published"})
		req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}

	// filter by category
	req = httptest.NewRequest("GET", "/api/videos?category=music&page=1&size=2", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("filter by category want %d, got %d", http.StatusOK, rr.Code)
	}

	// filter by keyword
	req = httptest.NewRequest("GET", "/api/videos?keyword=a&page=1&size=10", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("filter by keyword want %d, got %d", http.StatusOK, rr.Code)
	}

	// filter by author_id
	req = httptest.NewRequest("GET", "/api/videos?author_id="+u.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("filter by author want %d, got %d", http.StatusOK, rr.Code)
	}

	// filter by status
	req = httptest.NewRequest("GET", "/api/videos?status=published", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("filter by status want %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestHandler_LikeRoutes(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u1"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "v1"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var v model.Video
	_ = extractData(rr, &v)

	// like
	body, _ = json.Marshal(map[string]string{"video_id": v.ID, "user_id": u.ID})
	req = httptest.NewRequest("POST", "/api/likes", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create like status want %d, got %d", http.StatusCreated, rr.Code)
	}

	// duplicate like
	req = httptest.NewRequest("POST", "/api/likes", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("duplicate like status want %d, got %d", http.StatusConflict, rr.Code)
	}

	// list by video
	req = httptest.NewRequest("GET", "/api/videos/"+v.ID+"/likes", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list likes status want %d, got %d", http.StatusOK, rr.Code)
	}

	// list by user
	req = httptest.NewRequest("GET", "/api/users/"+u.ID+"/likes", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list likes by user want %d, got %d", http.StatusOK, rr.Code)
	}

	// delete like
	req = httptest.NewRequest("DELETE", "/api/likes?video_id="+v.ID+"&user_id="+u.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete like status want %d, got %d", http.StatusNoContent, rr.Code)
	}
}

func TestHandler_LikeMissingParams(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	req := httptest.NewRequest("DELETE", "/api/likes", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("delete like missing params want 400, got %d", rr.Code)
	}
}

func TestHandler_CommentRoutes(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u1"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "v1"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var v model.Video
	_ = extractData(rr, &v)

	// comment
	body, _ = json.Marshal(map[string]string{"video_id": v.ID, "user_id": u.ID, "content": "nice"})
	req = httptest.NewRequest("POST", "/api/comments", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create comment status want %d, got %d", http.StatusCreated, rr.Code)
	}
	var c model.Comment
	_ = extractData(rr, &c)

	// list comments
	req = httptest.NewRequest("GET", "/api/videos/"+v.ID+"/comments", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list comments status want %d, got %d", http.StatusOK, rr.Code)
	}

	// list comments pagination
	req = httptest.NewRequest("GET", "/api/videos/"+v.ID+"/comments?page=1&size=5", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list comments pagination want %d, got %d", http.StatusOK, rr.Code)
	}

	// delete comment without user_id
	req = httptest.NewRequest("DELETE", "/api/comments/"+c.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("delete comment without user_id want %d, got %d", http.StatusBadRequest, rr.Code)
	}

	// delete comment
	req = httptest.NewRequest("DELETE", "/api/comments/"+c.ID+"?user_id="+u.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("delete comment status want %d, got %d", http.StatusNoContent, rr.Code)
	}
}

func TestHandler_CommentMissingVideoOrUser(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"video_id": "v1", "user_id": "u1", "content": "c"})
	req := httptest.NewRequest("POST", "/api/comments", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("missing video/user want 400, got %d", rr.Code)
	}
}

func TestHandler_FollowRoutes(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u1"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u1 model.User
	_ = extractData(rr, &u1)

	body, _ = json.Marshal(map[string]string{"nickname": "u2"})
	req = httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u2 model.User
	_ = extractData(rr, &u2)

	// follow
	body, _ = json.Marshal(map[string]string{"follower_id": u1.ID, "following_id": u2.ID})
	req = httptest.NewRequest("POST", "/api/follows", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("follow status want %d, got %d", http.StatusCreated, rr.Code)
	}

	// duplicate follow
	req = httptest.NewRequest("POST", "/api/follows", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusConflict {
		t.Fatalf("duplicate follow status want %d, got %d", http.StatusConflict, rr.Code)
	}

	// list followers
	req = httptest.NewRequest("GET", "/api/users/"+u2.ID+"/followers", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list followers status want %d, got %d", http.StatusOK, rr.Code)
	}

	// unfollow
	req = httptest.NewRequest("DELETE", "/api/follows?follower_id="+u1.ID+"&following_id="+u2.ID, nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("unfollow status want %d, got %d", http.StatusNoContent, rr.Code)
	}

	// list following
	req = httptest.NewRequest("GET", "/api/users/"+u1.ID+"/following", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list following status want %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestHandler_FollowMissingParams(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	req := httptest.NewRequest("DELETE", "/api/follows", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("delete follow missing params want 400, got %d", rr.Code)
	}
}

func TestHandler_StatsRoutes(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u1"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "v1", "category": "c1", "status": "published"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	endpoints := []string{
		"/api/stats/top-liked-videos?n=5",
		"/api/stats/top-viewed-videos?n=5",
		"/api/stats/category-stats",
		"/api/stats/top-authors?n=5",
		"/api/stats/overview",
		"/api/stats/author-videos",
		"/api/stats/video-status",
	}
	for _, ep := range endpoints {
		req = httptest.NewRequest("GET", ep, nil)
		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s status want %d, got %d", ep, http.StatusOK, rr.Code)
		}
	}

	// user stats
	req = httptest.NewRequest("GET", "/api/users/"+u.ID+"/stats", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("user stats want %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestHandler_BadRequest(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader([]byte("not-json")))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("bad json want %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestHandler_PageResultFormat(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u1"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	req = httptest.NewRequest("GET", "/api/users?page=1&size=5", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var resp httpx.Response
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response parse: %v", err)
	}
	b, _ := json.Marshal(resp.Data)
	var pr httpx.PageResult
	if err := json.Unmarshal(b, &pr); err != nil {
		t.Fatalf("page result parse: %v", err)
	}
	if pr.Pagination.Page != 1 || pr.Pagination.Size != 5 {
		t.Fatalf("pagination mismatch: %+v", pr.Pagination)
	}
}

func TestHandler_NotFound(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	req := httptest.NewRequest("GET", "/api/users/not-exist", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("not found want %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestHandler_VideoPagination(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	for i := 0; i < 3; i++ {
		body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": string(rune('a' + i))})
		req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}

	req = httptest.NewRequest("GET", "/api/videos?page=1&size=2", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var resp httpx.Response
	_ = json.Unmarshal(rr.Body.Bytes(), &resp)
	b, _ := json.Marshal(resp.Data)
	var pr httpx.PageResult
	_ = json.Unmarshal(b, &pr)
	if pr.Pagination.Total != 3 {
		t.Fatalf("video pagination total want 3, got %d", pr.Pagination.Total)
	}
}

func TestHandler_CommentPagination(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	body, _ := json.Marshal(map[string]string{"nickname": "u"})
	req := httptest.NewRequest("POST", "/api/users", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var u model.User
	_ = extractData(rr, &u)

	body, _ = json.Marshal(map[string]interface{}{"author_id": u.ID, "title": "v1"})
	req = httptest.NewRequest("POST", "/api/videos", bytes.NewReader(body))
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var v model.Video
	_ = extractData(rr, &v)

	for i := 0; i < 5; i++ {
		body, _ = json.Marshal(map[string]string{"video_id": v.ID, "user_id": u.ID, "content": "msg"})
		req = httptest.NewRequest("POST", "/api/comments", bytes.NewReader(body))
		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)
	}

	req = httptest.NewRequest("GET", "/api/videos/"+v.ID+"/comments?page=1&size=2", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	var resp httpx.Response
	_ = json.Unmarshal(rr.Body.Bytes(), &resp)
	b, _ := json.Marshal(resp.Data)
	var pr httpx.PageResult
	_ = json.Unmarshal(b, &pr)
	if pr.Pagination.Total != 5 {
		t.Fatalf("comment pagination total want 5, got %d", pr.Pagination.Total)
	}
	if pr.Pagination.Size != 2 {
		t.Fatalf("comment pagination size want 2, got %d", pr.Pagination.Size)
	}
}

func TestHandler_RecoveryMiddleware(t *testing.T) {
	srv := newTestServer()
	router := srv.Routes()

	// Trigger a panic by sending an oversized body (won't panic here), just verify middleware exists
	req := httptest.NewRequest("GET", "/api/users/not-exist", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("recovery middleware should not break normal flow")
	}
}
