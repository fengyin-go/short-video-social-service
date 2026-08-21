package httpx

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSON(t *testing.T) {
	w := httptest.NewRecorder()
	JSON(w, http.StatusOK, 0, "ok", map[string]string{"key": "val"})
	if w.Code != http.StatusOK {
		t.Fatalf("status want %d, got %d", http.StatusOK, w.Code)
	}
	ct := w.Header().Get("Content-Type")
	if !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type want json, got %s", ct)
	}
	var resp Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Code != 0 || resp.Message != "ok" {
		t.Fatalf("response mismatch")
	}
}

func TestOK(t *testing.T) {
	w := httptest.NewRecorder()
	OK(w, "hello")
	if w.Code != http.StatusOK {
		t.Fatalf("status want %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCreated(t *testing.T) {
	w := httptest.NewRecorder()
	Created(w, "hello")
	if w.Code != http.StatusCreated {
		t.Fatalf("status want %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestNoContent(t *testing.T) {
	w := httptest.NewRecorder()
	NoContent(w)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status want %d, got %d", http.StatusNoContent, w.Code)
	}
}

func TestErrorHelpers(t *testing.T) {
	tests := []struct {
		fn     func(http.ResponseWriter, string)
		status int
	}{
		{BadRequest, http.StatusBadRequest},
		{Unauthorized, http.StatusUnauthorized},
		{Forbidden, http.StatusForbidden},
		{NotFound, http.StatusNotFound},
		{Conflict, http.StatusConflict},
		{InternalError, http.StatusInternalServerError},
	}
	for _, tc := range tests {
		w := httptest.NewRecorder()
		tc.fn(w, "msg")
		if w.Code != tc.status {
			t.Fatalf("status want %d, got %d", tc.status, w.Code)
		}
	}
}

func TestDecode(t *testing.T) {
	body := bytes.NewReader([]byte(`{"name":"alice"}`))
	req := httptest.NewRequest("POST", "/", body)
	req.Header.Set("Content-Type", "application/json")
	var dst struct{ Name string }
	if err := Decode(req, &dst); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if dst.Name != "alice" {
		t.Fatalf("name mismatch")
	}
}

func TestDecodeMultipleJSON(t *testing.T) {
	body := bytes.NewReader([]byte(`{"name":"alice"}{"name":"bob"}`))
	req := httptest.NewRequest("POST", "/", body)
	var dst struct{ Name string }
	if err := Decode(req, &dst); err == nil {
		t.Fatalf("multiple json should fail")
	}
}

func TestDecodeInvalidJSON(t *testing.T) {
	body := bytes.NewReader([]byte(`not-json`))
	req := httptest.NewRequest("POST", "/", body)
	var dst struct{ Name string }
	if err := Decode(req, &dst); err == nil {
		t.Fatalf("invalid json should fail")
	}
}

func TestParsePagination(t *testing.T) {
	req := httptest.NewRequest("GET", "/?page=2&size=50", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Page != 2 || pp.Size != 50 {
		t.Fatalf("pagination mismatch: %+v", pp)
	}
}

func TestParsePaginationDefaults(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Page != 1 || pp.Size != 20 {
		t.Fatalf("pagination defaults mismatch: %+v", pp)
	}
}

func TestParsePaginationMaxSize(t *testing.T) {
	req := httptest.NewRequest("GET", "/?size=200", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Size != 100 {
		t.Fatalf("max size clamp mismatch: %d", pp.Size)
	}
}

func TestParsePaginationNegative(t *testing.T) {
	req := httptest.NewRequest("GET", "/?page=-1&size=-5", nil)
	pp := ParsePagination(req, 20, 100)
	if pp.Page != 1 || pp.Size != 20 {
		t.Fatalf("negative pagination mismatch: %+v", pp)
	}
}
