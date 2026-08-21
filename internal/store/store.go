// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"shortvideo/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// User
	CreateUser(u *model.User) error
	GetUser(id string) (*model.User, error)
	ListUsers() []*model.User
	UpdateUser(u *model.User) error
	DeleteUser(id string) error

	// Video
	CreateVideo(v *model.Video) error
	GetVideo(id string) (*model.Video, error)
	ListVideos() []*model.Video
	UpdateVideo(v *model.Video) error
	DeleteVideo(id string) error

	// Like
	CreateLike(l *model.Like) error
	GetLike(id string) (*model.Like, error)
	ListLikes() []*model.Like
	DeleteLike(id string) error
	GetLikeByVideoAndUser(videoID, userID string) (*model.Like, error)

	// Comment
	CreateComment(c *model.Comment) error
	GetComment(id string) (*model.Comment, error)
	ListComments() []*model.Comment
	DeleteComment(id string) error

	// Follow
	CreateFollow(f *model.Follow) error
	GetFollow(id string) (*model.Follow, error)
	ListFollows() []*model.Follow
	UpdateFollow(f *model.Follow) error
	GetFollowByPair(followerID, followingID string) (*model.Follow, error)
}
