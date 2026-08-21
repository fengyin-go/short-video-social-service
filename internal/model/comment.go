package model

import (
	"strings"
	"time"
)

type Comment struct {
	ID        string    `json:"id"`
	VideoID   string    `json:"video_id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Comment) Validate() error {
	c.Content = strings.TrimSpace(c.Content)
	if c.Content == "" {
		return NewValidationError("content", "评论内容不能为空")
	}
	if c.VideoID == "" {
		return NewValidationError("video_id", "视频不能为空")
	}
	if c.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	return nil
}
