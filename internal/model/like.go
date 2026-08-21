package model

import "time"

type Like struct {
	ID        string    `json:"id"`
	VideoID   string    `json:"video_id"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (l *Like) Validate() error {
	if l.VideoID == "" {
		return NewValidationError("video_id", "视频不能为空")
	}
	if l.UserID == "" {
		return NewValidationError("user_id", "用户不能为空")
	}
	return nil
}
