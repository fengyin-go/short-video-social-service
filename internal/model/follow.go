package model

import "time"

const (
	FollowStatusFollowing   = "following"
	FollowStatusUnfollowed  = "unfollowed"
)

type Follow struct {
	ID          string    `json:"id"`
	FollowerID  string    `json:"follower_id"`
	FollowingID string    `json:"following_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (f *Follow) Validate() error {
	if f.FollowerID == "" {
		return NewValidationError("follower_id", "关注者不能为空")
	}
	if f.FollowingID == "" {
		return NewValidationError("following_id", "被关注者不能为空")
	}
	if f.FollowerID == f.FollowingID {
		return NewValidationError("follower_id", "不能关注自己")
	}
	if f.Status == "" {
		f.Status = FollowStatusFollowing
	}
	if f.Status != FollowStatusFollowing && f.Status != FollowStatusUnfollowed {
		return NewValidationError("status", "关注状态不合法")
	}
	return nil
}
