package service

import (
	"time"

	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/pkg/idgen"
)

func (s *Service) Follow(input model.Follow) (*model.Follow, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUser(input.FollowerID); err != nil {
		return nil, model.NewValidationError("follower_id", "关注者不存在")
	}
	if _, err := s.store.GetUser(input.FollowingID); err != nil {
		return nil, model.NewValidationError("following_id", "被关注者不存在")
	}
	exist, err := s.store.GetFollowByPair(input.FollowerID, input.FollowingID)
	if err == nil {
		if exist.Status == model.FollowStatusFollowing {
			return nil, store.ErrConflict
		}
		exist.Status = model.FollowStatusFollowing
		exist.UpdatedAt = time.Now()
		if err := s.store.UpdateFollow(exist); err != nil {
			return nil, err
		}
		s.adjustFollowCounts(input.FollowerID, input.FollowingID, 1)
		return exist, nil
	}
	f := &model.Follow{
		ID:          idgen.Hex(),
		FollowerID:  input.FollowerID,
		FollowingID: input.FollowingID,
		Status:      model.FollowStatusFollowing,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.store.CreateFollow(f); err != nil {
		return nil, err
	}
	s.adjustFollowCounts(input.FollowerID, input.FollowingID, 1)
	return f, nil
}

func (s *Service) Unfollow(followerID, followingID string) error {
	f, err := s.store.GetFollowByPair(followerID, followingID)
	if err != nil {
		return err
	}
	if f.Status == model.FollowStatusUnfollowed {
		return store.ErrConflict
	}
	f.Status = model.FollowStatusUnfollowed
	f.UpdatedAt = time.Now()
	if err := s.store.UpdateFollow(f); err != nil {
		return err
	}
	s.adjustFollowCounts(followerID, followingID, -1)
	return nil
}

func (s *Service) adjustFollowCounts(followerID, followingID string, delta int) {
	follower, err := s.store.GetUser(followerID)
	if err == nil {
		follower.Following += delta
		if follower.Following < 0 {
			follower.Following = 0
		}
		follower.UpdatedAt = time.Now()
		_ = s.store.UpdateUser(follower)
	}
	following, err := s.store.GetUser(followingID)
	if err == nil {
		following.Followers += delta
		if following.Followers < 0 {
			following.Followers = 0
		}
		following.UpdatedAt = time.Now()
		_ = s.store.UpdateUser(following)
	}
}

func (s *Service) ListFollowers(userID string) ([]*model.Follow, error) {
	all := s.store.ListFollows()
	list := make([]*model.Follow, 0)
	for _, f := range all {
		if f.FollowingID == userID && f.Status == model.FollowStatusFollowing {
			list = append(list, f)
		}
	}
	return list, nil
}

func (s *Service) ListFollowing(userID string) ([]*model.Follow, error) {
	all := s.store.ListFollows()
	list := make([]*model.Follow, 0)
	for _, f := range all {
		if f.FollowerID == userID && f.Status == model.FollowStatusFollowing {
			list = append(list, f)
		}
	}
	return list, nil
}
