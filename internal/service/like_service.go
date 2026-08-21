package service

import (
	"time"

	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/pkg/idgen"
)

func (s *Service) CreateLike(input model.Like) (*model.Like, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetVideo(input.VideoID); err != nil {
		return nil, model.NewValidationError("video_id", "视频不存在")
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	if _, err := s.store.GetLikeByVideoAndUser(input.VideoID, input.UserID); err == nil {
		return nil, store.ErrConflict
	}
	l := &model.Like{
		ID:        idgen.Hex(),
		VideoID:   input.VideoID,
		UserID:    input.UserID,
		CreatedAt: time.Now(),
	}
	if err := s.store.CreateLike(l); err != nil {
		return nil, err
	}
	v, err := s.store.GetVideo(input.VideoID)
	if err == nil {
		v.Likes++
		v.UpdatedAt = time.Now()
		_ = s.store.UpdateVideo(v)
	}
	return l, nil
}

func (s *Service) DeleteLike(videoID, userID string) error {
	l, err := s.store.GetLikeByVideoAndUser(videoID, userID)
	if err != nil {
		return err
	}
	if err := s.store.DeleteLike(l.ID); err != nil {
		return err
	}
	v, err := s.store.GetVideo(videoID)
	if err == nil && v.Likes > 0 {
		v.Likes--
		v.UpdatedAt = time.Now()
		_ = s.store.UpdateVideo(v)
	}
	return nil
}

func (s *Service) ListLikesByVideo(videoID string) ([]*model.Like, error) {
	all := s.store.ListLikes()
	list := make([]*model.Like, 0)
	for _, l := range all {
		if l.VideoID == videoID {
			list = append(list, l)
		}
	}
	return list, nil
}

func (s *Service) ListLikesByUser(userID string) ([]*model.Like, error) {
	all := s.store.ListLikes()
	list := make([]*model.Like, 0)
	for _, l := range all {
		if l.UserID == userID {
			list = append(list, l)
		}
	}
	return list, nil
}
