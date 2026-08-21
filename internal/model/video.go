package model

import (
	"strings"
	"time"
)

const (
	VideoStatusPublished  = "published"
	VideoStatusReviewing  = "reviewing"
	VideoStatusRemoved    = "removed"
)

type Video struct {
	ID          string    `json:"id"`
	AuthorID    string    `json:"author_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Cover       string    `json:"cover"`
	Duration    int       `json:"duration"`
	Category    string    `json:"category"`
	Status      string    `json:"status"`
	Views       int       `json:"views"`
	Likes       int       `json:"likes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (v *Video) Validate() error {
	v.Title = strings.TrimSpace(v.Title)
	if v.Title == "" {
		return NewValidationError("title", "标题不能为空")
	}
	if v.AuthorID == "" {
		return NewValidationError("author_id", "作者不能为空")
	}
	if v.Status == "" {
		v.Status = VideoStatusReviewing
	}
	if v.Status != VideoStatusPublished && v.Status != VideoStatusReviewing && v.Status != VideoStatusRemoved {
		return NewValidationError("status", "视频状态不合法")
	}
	return nil
}

var videoTransitions = map[string]map[string]bool{
	VideoStatusReviewing: {VideoStatusPublished: true, VideoStatusRemoved: true},
	VideoStatusPublished: {VideoStatusRemoved: true, VideoStatusReviewing: true},
	VideoStatusRemoved:   {VideoStatusReviewing: true},
}

func CanTransitionVideo(from, to string) bool {
	if m, ok := videoTransitions[from]; ok {
		return m[to]
	}
	return false
}

type VideoFilter struct {
	Category  string
	AuthorID  string
	Status    string
	Keyword   string
}

func (f VideoFilter) Match(v *Video) bool {
	if f.Category != "" && v.Category != f.Category {
		return false
	}
	if f.AuthorID != "" && v.AuthorID != f.AuthorID {
		return false
	}
	if f.Status != "" && v.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(v.Title), k) && !strings.Contains(strings.ToLower(v.Description), k) {
			return false
		}
	}
	return true
}
