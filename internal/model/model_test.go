package model

import "testing"

func TestUserValidate(t *testing.T) {
	u := &User{Nickname: "  alice  ", Status: ""}
	if err := u.Validate(); err != nil {
		t.Fatalf("valid user should pass: %v", err)
	}
	if u.Nickname != "alice" {
		t.Fatalf("nickname trimmed")
	}
	if u.Status != UserStatusActive {
		t.Fatalf("default status active")
	}
	u2 := &User{Nickname: ""}
	if err := u2.Validate(); err == nil {
		t.Fatalf("empty nickname should fail")
	}
	u3 := &User{Nickname: "bob", Status: "unknown"}
	if err := u3.Validate(); err == nil {
		t.Fatalf("unknown status should fail")
	}
}

func TestUserFilter(t *testing.T) {
	u := &User{Nickname: "AliceWonder", Status: UserStatusActive}
	f := UserFilter{Keyword: "wonder", Status: UserStatusActive}
	if !f.Match(u) {
		t.Fatalf("should match")
	}
	f2 := UserFilter{Keyword: "xyz"}
	if f2.Match(u) {
		t.Fatalf("should not match")
	}
	f3 := UserFilter{Status: UserStatusBanned}
	if f3.Match(u) {
		t.Fatalf("status mismatch")
	}
}

func TestVideoValidate(t *testing.T) {
	v := &Video{Title: "  hello  ", AuthorID: "u1", Status: ""}
	if err := v.Validate(); err != nil {
		t.Fatalf("valid video should pass: %v", err)
	}
	if v.Title != "hello" {
		t.Fatalf("title trimmed")
	}
	if v.Status != VideoStatusReviewing {
		t.Fatalf("default status reviewing")
	}
	v2 := &Video{Title: ""}
	if err := v2.Validate(); err == nil {
		t.Fatalf("empty title should fail")
	}
	v3 := &Video{Title: "t", AuthorID: "", Status: "bad"}
	if err := v3.Validate(); err == nil {
		t.Fatalf("bad status should fail")
	}
}

func TestVideoFilter(t *testing.T) {
	v := &Video{Title: "apple pie", Description: "tasty", Category: "food", AuthorID: "u1", Status: VideoStatusPublished}
	f := VideoFilter{Category: "food", AuthorID: "u1", Status: VideoStatusPublished, Keyword: "apple"}
	if !f.Match(v) {
		t.Fatalf("should match")
	}
	f2 := VideoFilter{Category: "pet"}
	if f2.Match(v) {
		t.Fatalf("category mismatch")
	}
	f3 := VideoFilter{Keyword: "tasty"}
	if !f3.Match(v) {
		t.Fatalf("keyword in desc should match")
	}
}

func TestVideoStatusTransition(t *testing.T) {
	if !CanTransitionVideo(VideoStatusReviewing, VideoStatusPublished) {
		t.Fatalf("reviewing -> published allowed")
	}
	if !CanTransitionVideo(VideoStatusReviewing, VideoStatusRemoved) {
		t.Fatalf("reviewing -> removed allowed")
	}
	if CanTransitionVideo(VideoStatusReviewing, VideoStatusReviewing) {
		t.Fatalf("reviewing -> reviewing not allowed")
	}
	if !CanTransitionVideo(VideoStatusPublished, VideoStatusRemoved) {
		t.Fatalf("published -> removed allowed")
	}
	if CanTransitionVideo(VideoStatusRemoved, VideoStatusPublished) {
		t.Fatalf("removed -> published not allowed")
	}
}

func TestLikeValidate(t *testing.T) {
	l := &Like{VideoID: "v1", UserID: "u1"}
	if err := l.Validate(); err != nil {
		t.Fatalf("valid like: %v", err)
	}
	l2 := &Like{VideoID: ""}
	if err := l2.Validate(); err == nil {
		t.Fatalf("empty video_id should fail")
	}
}

func TestCommentValidate(t *testing.T) {
	c := &Comment{Content: "  nice  ", VideoID: "v1", UserID: "u1"}
	if err := c.Validate(); err != nil {
		t.Fatalf("valid comment: %v", err)
	}
	if c.Content != "nice" {
		t.Fatalf("content trimmed")
	}
	c2 := &Comment{Content: ""}
	if err := c2.Validate(); err == nil {
		t.Fatalf("empty content should fail")
	}
}

func TestFollowValidate(t *testing.T) {
	f := &Follow{FollowerID: "u1", FollowingID: "u2", Status: ""}
	if err := f.Validate(); err != nil {
		t.Fatalf("valid follow: %v", err)
	}
	if f.Status != FollowStatusFollowing {
		t.Fatalf("default status following")
	}
	f2 := &Follow{FollowerID: "u1", FollowingID: "u1"}
	if err := f2.Validate(); err == nil {
		t.Fatalf("self follow should fail")
	}
	f3 := &Follow{FollowerID: "", FollowingID: "u2", Status: "bad"}
	if err := f3.Validate(); err == nil {
		t.Fatalf("bad status should fail")
	}
}

func TestValidationError(t *testing.T) {
	e := NewValidationError("name", "required")
	if e.Error() != "name: required" {
		t.Fatalf("error string mismatch")
	}
	if !IsValidationError(e) {
		t.Fatalf("should be validation error")
	}
	if IsValidationError(nil) {
		t.Fatalf("nil should not be validation error")
	}
}
