package store

import (
	"testing"
	"time"

	"shortvideo/internal/model"
)

func TestMemoryStore_UserCRUD(t *testing.T) {
	s := NewMemoryStore()
	u := &model.User{ID: "u1", Nickname: "alice", Status: model.UserStatusActive, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.CreateUser(u); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := s.CreateUser(&model.User{ID: "u2", Nickname: "alice"}); err != ErrConflict {
		t.Fatalf("duplicate nickname should conflict: got %v", err)
	}
	got, err := s.GetUser("u1")
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if got.Nickname != "alice" {
		t.Fatalf("nickname mismatch")
	}
	if _, err := s.GetUser("ux"); err != ErrNotFound {
		t.Fatalf("get missing user should not found")
	}
	u.Nickname = "alice2"
	if err := s.UpdateUser(u); err != nil {
		t.Fatalf("update user: %v", err)
	}
	if err := s.DeleteUser("u1"); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if _, err := s.GetUser("u1"); err != ErrNotFound {
		t.Fatalf("deleted user should not found")
	}
}

func TestMemoryStore_UserUpdateConflict(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateUser(&model.User{ID: "u1", Nickname: "alice"})
	_ = s.CreateUser(&model.User{ID: "u2", Nickname: "bob"})
	u2, _ := s.GetUser("u2")
	u2.Nickname = "alice"
	if err := s.UpdateUser(u2); err != ErrConflict {
		t.Fatalf("update duplicate nickname should conflict: got %v", err)
	}
}

func TestMemoryStore_UserListEmpty(t *testing.T) {
	s := NewMemoryStore()
	list := s.ListUsers()
	if len(list) != 0 {
		t.Fatalf("empty list want 0")
	}
}

func TestMemoryStore_VideoCRUD(t *testing.T) {
	s := NewMemoryStore()
	v := &model.Video{ID: "v1", AuthorID: "u1", Title: "hello", Status: model.VideoStatusPublished, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.CreateVideo(v); err != nil {
		t.Fatalf("create video: %v", err)
	}
	got, err := s.GetVideo("v1")
	if err != nil {
		t.Fatalf("get video: %v", err)
	}
	if got.Title != "hello" {
		t.Fatalf("title mismatch")
	}
	if _, err := s.GetVideo("vx"); err != ErrNotFound {
		t.Fatalf("get missing video should not found")
	}
	v.Title = "world"
	if err := s.UpdateVideo(v); err != nil {
		t.Fatalf("update video: %v", err)
	}
	if err := s.DeleteVideo("v1"); err != nil {
		t.Fatalf("delete video: %v", err)
	}
	if _, err := s.GetVideo("v1"); err != ErrNotFound {
		t.Fatalf("deleted video should not found")
	}
}

func TestMemoryStore_VideoList(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateVideo(&model.Video{ID: "v1", AuthorID: "u1", Title: "a"})
	_ = s.CreateVideo(&model.Video{ID: "v2", AuthorID: "u2", Title: "b"})
	list := s.ListVideos()
	if len(list) != 2 {
		t.Fatalf("list want 2, got %d", len(list))
	}
}

func TestMemoryStore_LikeDuplicate(t *testing.T) {
	s := NewMemoryStore()
	l := &model.Like{ID: "l1", VideoID: "v1", UserID: "u1", CreatedAt: time.Now()}
	if err := s.CreateLike(l); err != nil {
		t.Fatalf("create like: %v", err)
	}
	if err := s.CreateLike(&model.Like{ID: "l2", VideoID: "v1", UserID: "u1"}); err != ErrConflict {
		t.Fatalf("duplicate like should conflict: got %v", err)
	}
	got, err := s.GetLikeByVideoAndUser("v1", "u1")
	if err != nil {
		t.Fatalf("get like by pair: %v", err)
	}
	if got.ID != "l1" {
		t.Fatalf("like id mismatch")
	}
	if err := s.DeleteLike("l1"); err != nil {
		t.Fatalf("delete like: %v", err)
	}
	if _, err := s.GetLike("l1"); err != ErrNotFound {
		t.Fatalf("deleted like should not found")
	}
}

func TestMemoryStore_LikeList(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateLike(&model.Like{ID: "l1", VideoID: "v1", UserID: "u1"})
	_ = s.CreateLike(&model.Like{ID: "l2", VideoID: "v2", UserID: "u1"})
	list := s.ListLikes()
	if len(list) != 2 {
		t.Fatalf("list want 2, got %d", len(list))
	}
}

func TestMemoryStore_LikeGetByPairNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetLikeByVideoAndUser("v1", "u1"); err != ErrNotFound {
		t.Fatalf("get like by pair missing should not found")
	}
}

func TestMemoryStore_CommentCRUD(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Comment{ID: "c1", VideoID: "v1", UserID: "u1", Content: "nice", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.CreateComment(c); err != nil {
		t.Fatalf("create comment: %v", err)
	}
	got, err := s.GetComment("c1")
	if err != nil {
		t.Fatalf("get comment: %v", err)
	}
	if got.Content != "nice" {
		t.Fatalf("content mismatch")
	}
	if err := s.DeleteComment("c1"); err != nil {
		t.Fatalf("delete comment: %v", err)
	}
	if _, err := s.GetComment("c1"); err != ErrNotFound {
		t.Fatalf("deleted comment should not found")
	}
}

func TestMemoryStore_CommentList(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateComment(&model.Comment{ID: "c1", VideoID: "v1", UserID: "u1", Content: "a"})
	_ = s.CreateComment(&model.Comment{ID: "c2", VideoID: "v1", UserID: "u2", Content: "b"})
	list := s.ListComments()
	if len(list) != 2 {
		t.Fatalf("list want 2, got %d", len(list))
	}
}

func TestMemoryStore_FollowDuplicate(t *testing.T) {
	s := NewMemoryStore()
	f := &model.Follow{ID: "f1", FollowerID: "u1", FollowingID: "u2", Status: model.FollowStatusFollowing, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.CreateFollow(f); err != nil {
		t.Fatalf("create follow: %v", err)
	}
	if err := s.CreateFollow(&model.Follow{ID: "f2", FollowerID: "u1", FollowingID: "u2"}); err != ErrConflict {
		t.Fatalf("duplicate follow should conflict: got %v", err)
	}
	got, err := s.GetFollowByPair("u1", "u2")
	if err != nil {
		t.Fatalf("get follow by pair: %v", err)
	}
	if got.ID != "f1" {
		t.Fatalf("follow id mismatch")
	}
	f.Status = model.FollowStatusUnfollowed
	if err := s.UpdateFollow(f); err != nil {
		t.Fatalf("update follow: %v", err)
	}
	if err := s.UpdateFollow(&model.Follow{ID: "fx"}); err != ErrNotFound {
		t.Fatalf("update missing follow should not found")
	}
}

func TestMemoryStore_FollowList(t *testing.T) {
	s := NewMemoryStore()
	_ = s.CreateFollow(&model.Follow{ID: "f1", FollowerID: "u1", FollowingID: "u2"})
	_ = s.CreateFollow(&model.Follow{ID: "f2", FollowerID: "u2", FollowingID: "u1"})
	list := s.ListFollows()
	if len(list) != 2 {
		t.Fatalf("list want 2, got %d", len(list))
	}
}

func TestMemoryStore_FollowGetByPairNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetFollowByPair("u1", "u2"); err != ErrNotFound {
		t.Fatalf("get follow by pair missing should not found")
	}
}

func TestMemoryStore_GetLikeNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetLike("l1"); err != ErrNotFound {
		t.Fatalf("get like missing should not found")
	}
}

func TestMemoryStore_GetFollowNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetFollow("f1"); err != ErrNotFound {
		t.Fatalf("get follow missing should not found")
	}
}

func TestMemoryStore_GetCommentNotFound(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetComment("c1"); err != ErrNotFound {
		t.Fatalf("get comment missing should not found")
	}
}

func TestMemoryStore_DeleteMissing(t *testing.T) {
	s := NewMemoryStore()
	if err := s.DeleteUser("ux"); err != ErrNotFound {
		t.Fatalf("delete missing user should not found")
	}
	if err := s.DeleteVideo("vx"); err != ErrNotFound {
		t.Fatalf("delete missing video should not found")
	}
	if err := s.DeleteLike("lx"); err != ErrNotFound {
		t.Fatalf("delete missing like should not found")
	}
	if err := s.DeleteComment("cx"); err != ErrNotFound {
		t.Fatalf("delete missing comment should not found")
	}
}
