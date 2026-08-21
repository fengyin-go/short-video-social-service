package service

import (
	"sort"
	"time"

	"shortvideo/internal/model"
	"shortvideo/pkg/idgen"
)

func (s *Service) CreateVideo(input model.Video) (*model.Video, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUser(input.AuthorID); err != nil {
		return nil, model.NewValidationError("author_id", "作者不存在")
	}
	v := &model.Video{
		ID:          idgen.Hex(),
		AuthorID:    input.AuthorID,
		Title:       input.Title,
		Description: input.Description,
		URL:         input.URL,
		Cover:       input.Cover,
		Duration:    input.Duration,
		Category:    input.Category,
		Status:      input.Status,
		Views:       0,
		Likes:       0,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateVideo(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *Service) GetVideo(id string) (*model.Video, error) {
	return s.store.GetVideo(id)
}

func (s *Service) ListVideos(filter model.VideoFilter, page, size int) ([]*model.Video, int, error) {
	all := s.store.ListVideos()
	matched := make([]*model.Video, 0, len(all))
	for _, v := range all {
		if filter.Match(v) {
			matched = append(matched, v)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Video{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateVideo(id string, input model.Video) (*model.Video, error) {
	v, err := s.store.GetVideo(id)
	if err != nil {
		return nil, err
	}
	if input.Title != "" {
		v.Title = input.Title
	}
	if input.Description != "" {
		v.Description = input.Description
	}
	if input.URL != "" {
		v.URL = input.URL
	}
	if input.Cover != "" {
		v.Cover = input.Cover
	}
	if input.Duration > 0 {
		v.Duration = input.Duration
	}
	if input.Category != "" {
		v.Category = input.Category
	}
	if input.Status != "" {
		v.Status = input.Status
	}
	v.UpdatedAt = time.Now()
	if err := v.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateVideo(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *Service) DeleteVideo(id string) error {
	return s.store.DeleteVideo(id)
}

func (s *Service) TransitionVideoStatus(id string, to string) (*model.Video, error) {
	v, err := s.store.GetVideo(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionVideo(v.Status, to) {
		return nil, model.NewValidationError("status", "状态流转不合法: "+v.Status+" -> "+to)
	}
	v.Status = to
	v.UpdatedAt = time.Now()
	if err := s.store.UpdateVideo(v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *Service) BatchUpdateVideoStatus(ids []string, to string) (int, error) {
	if to != model.VideoStatusPublished && to != model.VideoStatusReviewing && to != model.VideoStatusRemoved {
		return 0, model.NewValidationError("status", "视频状态不合法")
	}
	count := 0
	for _, id := range ids {
		v, err := s.store.GetVideo(id)
		if err != nil {
			continue
		}
		if !model.CanTransitionVideo(v.Status, to) {
			continue
		}
		v.Status = to
		v.UpdatedAt = time.Now()
		if err := s.store.UpdateVideo(v); err == nil {
			count++
		}
	}
	return count, nil
}

func (s *Service) IncrementVideoViews(id string) (*model.Video, error) {
	v, err := s.store.GetVideo(id)
	if err != nil {
		return nil, err
	}
	v.Views++
	v.UpdatedAt = time.Now()
	if err := s.store.UpdateVideo(v); err != nil {
		return nil, err
	}
	return v, nil
}
