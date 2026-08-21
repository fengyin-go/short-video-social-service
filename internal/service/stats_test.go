package service

import (
	"testing"

	"shortvideo/internal/model"
)

func TestService_AuthorVideoStats(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	u2, _ := svc.CreateUser(model.User{Nickname: "b"})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u1.ID, Title: "v1", Category: "c1", Status: model.VideoStatusPublished})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u1.ID, Title: "v2", Category: "c1", Status: model.VideoStatusPublished})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u2.ID, Title: "v3", Category: "c2", Status: model.VideoStatusPublished})
	stats := svc.AuthorVideoStats()
	if len(stats) != 2 {
		t.Fatalf("author stats want 2, got %d", len(stats))
	}
	if stats[0].Count < stats[1].Count {
		t.Fatalf("should be sorted desc")
	}
	found := false
	for _, s := range stats {
		if s.AuthorID == u1.ID && s.Count == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("u1 should have 2 videos")
	}
}

func TestService_VideoStatusStats(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "v1", Status: model.VideoStatusPublished})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "v2", Status: model.VideoStatusReviewing})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "v3", Status: model.VideoStatusPublished})
	stats := svc.VideoStatusStats()
	if stats[model.VideoStatusPublished] != 2 {
		t.Fatalf("published want 2, got %d", stats[model.VideoStatusPublished])
	}
	if stats[model.VideoStatusReviewing] != 1 {
		t.Fatalf("reviewing want 1, got %d", stats[model.VideoStatusReviewing])
	}
}

func TestService_FollowerFollowingCount(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	u2, _ := svc.CreateUser(model.User{Nickname: "b"})
	u3, _ := svc.CreateUser(model.User{Nickname: "c"})
	_, _ = svc.Follow(model.Follow{FollowerID: u2.ID, FollowingID: u1.ID})
	_, _ = svc.Follow(model.Follow{FollowerID: u3.ID, FollowingID: u1.ID})
	_, _ = svc.Follow(model.Follow{FollowerID: u1.ID, FollowingID: u2.ID})
	if svc.FollowerCount(u1.ID) != 2 {
		t.Fatalf("u1 followers want 2, got %d", svc.FollowerCount(u1.ID))
	}
	if svc.FollowingCount(u1.ID) != 1 {
		t.Fatalf("u1 following want 1, got %d", svc.FollowingCount(u1.ID))
	}
	if svc.FollowerCount(u2.ID) != 1 {
		t.Fatalf("u2 followers want 1, got %d", svc.FollowerCount(u2.ID))
	}
	if svc.FollowingCount(u2.ID) != 1 {
		t.Fatalf("u2 following want 1, got %d", svc.FollowingCount(u2.ID))
	}
	if svc.FollowerCount(u3.ID) != 0 {
		t.Fatalf("u3 followers want 0, got %d", svc.FollowerCount(u3.ID))
	}
	if svc.FollowingCount(u3.ID) != 1 {
		t.Fatalf("u3 following want 1, got %d", svc.FollowingCount(u3.ID))
	}
}

func TestService_TopVideosByLikesEmpty(t *testing.T) {
	svc := newTestService()
	res := svc.TopVideosByLikes(5)
	if len(res) != 0 {
		t.Fatalf("empty top liked want 0")
	}
}

func TestService_TopVideosByViewsEmpty(t *testing.T) {
	svc := newTestService()
	res := svc.TopVideosByViews(5)
	if len(res) != 0 {
		t.Fatalf("empty top viewed want 0")
	}
}

func TestService_TopAuthorsByFollowersEmpty(t *testing.T) {
	svc := newTestService()
	res := svc.TopAuthorsByFollowers(5)
	if len(res) != 0 {
		t.Fatalf("empty top authors want 0")
	}
}

func TestService_CategoryStatsEmpty(t *testing.T) {
	svc := newTestService()
	res := svc.CategoryStats()
	if len(res) != 0 {
		t.Fatalf("empty category stats want 0")
	}
}

func TestService_AuthorVideoStatsEmpty(t *testing.T) {
	svc := newTestService()
	res := svc.AuthorVideoStats()
	if len(res) != 0 {
		t.Fatalf("empty author video stats want 0")
	}
}

func TestService_VideoStatusStatsEmpty(t *testing.T) {
	svc := newTestService()
	res := svc.VideoStatusStats()
	if len(res) != 0 {
		t.Fatalf("empty video status stats want 0")
	}
}

func TestService_FollowerCountMissing(t *testing.T) {
	svc := newTestService()
	if svc.FollowerCount("missing") != 0 {
		t.Fatalf("missing follower count want 0")
	}
}

func TestService_FollowingCountMissing(t *testing.T) {
	svc := newTestService()
	if svc.FollowingCount("missing") != 0 {
		t.Fatalf("missing following count want 0")
	}
}
