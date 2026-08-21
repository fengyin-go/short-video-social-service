package service

import (
	"sort"
	"time"

	"shortvideo/internal/model"
	"shortvideo/pkg/idgen"
)

func (s *Service) CreateComment(input model.Comment) (*model.Comment, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetVideo(input.VideoID); err != nil {
		return nil, model.NewValidationError("video_id", "视频不存在")
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	c := &model.Comment{
		ID:        idgen.Hex(),
		VideoID:   input.VideoID,
		UserID:    input.UserID,
		Content:   input.Content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.CreateComment(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetComment(id string) (*model.Comment, error) {
	return s.store.GetComment(id)
}

func (s *Service) ListCommentsByVideo(videoID string, page, size int) ([]*model.Comment, int, error) {
	all := s.store.ListComments()
	matched := make([]*model.Comment, 0)
	for _, c := range all {
		if c.VideoID == videoID {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Comment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteComment(id string, userID string) error {
	c, err := s.store.GetComment(id)
	if err != nil {
		return err
	}
	if c.UserID != userID {
		return model.NewValidationError("user_id", "无权删除该评论")
	}
	return s.store.DeleteComment(id)
}
