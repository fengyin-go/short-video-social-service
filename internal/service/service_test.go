package service

import (
	"testing"

	"shortvideo/internal/config"
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_CreateUser(t *testing.T) {
	svc := newTestService()
	u, err := svc.CreateUser(model.User{Nickname: "alice"})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if u.ID == "" {
		t.Fatalf("user id empty")
	}
	if u.Status != model.UserStatusActive {
		t.Fatalf("user status default active")
	}
	_, err = svc.CreateUser(model.User{Nickname: ""})
	if err == nil {
		t.Fatalf("empty nickname should fail")
	}
	_, err = svc.CreateUser(model.User{Nickname: "alice"})
	if err == nil {
		t.Fatalf("duplicate nickname should fail")
	}
}

func TestService_UserCRUD(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "bob"})
	got, err := svc.GetUser(u.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if got.Nickname != "bob" {
		t.Fatalf("nickname mismatch")
	}
	updated, err := svc.UpdateUser(u.ID, model.User{Nickname: "robert"})
	if err != nil {
		t.Fatalf("update user: %v", err)
	}
	if updated.Nickname != "robert" {
		t.Fatalf("updated nickname mismatch")
	}
	if err := svc.DeleteUser(u.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if _, err := svc.GetUser(u.ID); err == nil {
		t.Fatalf("deleted user should error")
	}
}

func TestService_ListUsersPagination(t *testing.T) {
	svc := newTestService()
	for i := 0; i < 5; i++ {
		_, _ = svc.CreateUser(model.User{Nickname: string(rune('a' + i))})
	}
	items, total, err := svc.ListUsers(model.UserFilter{}, 1, 2)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	if total != 5 {
		t.Fatalf("total want 5, got %d", total)
	}
	if len(items) != 2 {
		t.Fatalf("page size want 2, got %d", len(items))
	}
	items, total, err = svc.ListUsers(model.UserFilter{}, 3, 2)
	if err != nil {
		t.Fatalf("list users page 3: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("last page want 1, got %d", len(items))
	}
}

func TestService_ListUsersKeyword(t *testing.T) {
	svc := newTestService()
	_, _ = svc.CreateUser(model.User{Nickname: "Alice"})
	_, _ = svc.CreateUser(model.User{Nickname: "Bob"})
	items, total, _ := svc.ListUsers(model.UserFilter{Keyword: "lic"}, 1, 10)
	if total != 1 {
		t.Fatalf("keyword total want 1, got %d", total)
	}
	if len(items) != 1 {
		t.Fatalf("keyword items want 1")
	}
}

func TestService_ListUsersStatus(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "a"})
	_, _ = svc.UpdateUser(u.ID, model.User{Status: model.UserStatusBanned})
	_, _ = svc.CreateUser(model.User{Nickname: "b"})
	items, total, _ := svc.ListUsers(model.UserFilter{Status: model.UserStatusBanned}, 1, 10)
	if total != 1 {
		t.Fatalf("status filter total want 1, got %d", total)
	}
	if len(items) != 1 {
		t.Fatalf("status filter items want 1")
	}
}

func TestService_CreateVideoAuthorCheck(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateVideo(model.Video{AuthorID: "no-exist", Title: "t"})
	if err == nil {
		t.Fatalf("missing author should fail")
	}
	u, _ := svc.CreateUser(model.User{Nickname: "author"})
	v, err := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "hello", Category: "music", Status: model.VideoStatusPublished})
	if err != nil {
		t.Fatalf("create video: %v", err)
	}
	if v.Status != model.VideoStatusPublished {
		t.Fatalf("video status mismatch")
	}
}

func TestService_VideoDefaultStatus(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, err := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	if err != nil {
		t.Fatalf("create video: %v", err)
	}
	if v.Status != model.VideoStatusReviewing {
		t.Fatalf("default status reviewing")
	}
}

func TestService_VideoViewsIncrement(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	v2, err := svc.IncrementVideoViews(v.ID)
	if err != nil {
		t.Fatalf("increment views: %v", err)
	}
	if v2.Views != 1 {
		t.Fatalf("views want 1, got %d", v2.Views)
	}
	v3, _ := svc.IncrementVideoViews(v.ID)
	if v3.Views != 2 {
		t.Fatalf("views want 2, got %d", v3.Views)
	}
}

func TestService_ListVideosFilter(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "apple", Category: "food", Status: model.VideoStatusPublished})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "banana", Category: "food", Status: model.VideoStatusReviewing})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "cat", Category: "pet", Status: model.VideoStatusPublished})
	items, total, _ := svc.ListVideos(model.VideoFilter{Category: "food"}, 1, 10)
	if total != 2 {
		t.Fatalf("food category want 2, got %d", total)
	}
	items, total, _ = svc.ListVideos(model.VideoFilter{Keyword: "ap"}, 1, 10)
	if total != 1 {
		t.Fatalf("keyword 'ap' want 1, got %d", total)
	}
	if len(items) != 1 {
		t.Fatalf("items len want 1")
	}
}

func TestService_ListVideosAuthorFilter(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	u2, _ := svc.CreateUser(model.User{Nickname: "b"})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u1.ID, Title: "v1"})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u2.ID, Title: "v2"})
	items, total, _ := svc.ListVideos(model.VideoFilter{AuthorID: u1.ID}, 1, 10)
	if total != 1 {
		t.Fatalf("author filter want 1, got %d", total)
	}
	if len(items) != 1 || items[0].Title != "v1" {
		t.Fatalf("author filter item mismatch")
	}
}

func TestService_VideoPaginationEmpty(t *testing.T) {
	svc := newTestService()
	items, total, err := svc.ListVideos(model.VideoFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list empty videos: %v", err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("empty list want 0")
	}
}

func TestService_LikeDuplicateAndCount(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	l1, err := svc.CreateLike(model.Like{VideoID: v.ID, UserID: u.ID})
	if err != nil {
		t.Fatalf("create like: %v", err)
	}
	vAfter, _ := svc.store.GetVideo(v.ID)
	if vAfter.Likes != 1 {
		t.Fatalf("likes want 1, got %d", vAfter.Likes)
	}
	_, err = svc.CreateLike(model.Like{VideoID: v.ID, UserID: u.ID})
	if err == nil {
		t.Fatalf("duplicate like should fail")
	}
	u2, _ := svc.CreateUser(model.User{Nickname: "u2"})
	_, _ = svc.CreateLike(model.Like{VideoID: v.ID, UserID: u2.ID})
	vAfter2, _ := svc.store.GetVideo(v.ID)
	if vAfter2.Likes != 2 {
		t.Fatalf("likes want 2, got %d", vAfter2.Likes)
	}
	if err := svc.DeleteLike(v.ID, u.ID); err != nil {
		t.Fatalf("delete like: %v", err)
	}
	vAfter3, _ := svc.store.GetVideo(v.ID)
	if vAfter3.Likes != 1 {
		t.Fatalf("likes after cancel want 1, got %d", vAfter3.Likes)
	}
	if err := svc.DeleteLike(v.ID, u.ID); err == nil {
		t.Fatalf("delete same like again should fail")
	}
	_ = l1
}

func TestService_LikeMissingVideoOrUser(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateLike(model.Like{VideoID: "v1", UserID: "u1"})
	if err == nil {
		t.Fatalf("missing video should fail")
	}
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	_, err = svc.CreateLike(model.Like{VideoID: "v1", UserID: u.ID})
	if err == nil {
		t.Fatalf("missing user should fail")
	}
}

func TestService_ListLikes(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	_, _ = svc.CreateLike(model.Like{VideoID: v.ID, UserID: u.ID})
	items, err := svc.ListLikesByVideo(v.ID)
	if err != nil {
		t.Fatalf("list likes by video: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("likes by video want 1")
	}
	items, err = svc.ListLikesByUser(u.ID)
	if err != nil {
		t.Fatalf("list likes by user: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("likes by user want 1")
	}
}

func TestService_CommentAndDeleteAuth(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	c, err := svc.CreateComment(model.Comment{VideoID: v.ID, UserID: u.ID, Content: "great"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	u2, _ := svc.CreateUser(model.User{Nickname: "u2"})
	if err := svc.DeleteComment(c.ID, u2.ID); err == nil {
		t.Fatalf("delete by other user should fail")
	}
	if err := svc.DeleteComment(c.ID, u.ID); err != nil {
		t.Fatalf("delete by owner: %v", err)
	}
}

func TestService_CommentPagination(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	for i := 0; i < 5; i++ {
		_, _ = svc.CreateComment(model.Comment{VideoID: v.ID, UserID: u.ID, Content: "c"})
	}
	items, total, err := svc.ListCommentsByVideo(v.ID, 1, 2)
	if err != nil {
		t.Fatalf("list comments: %v", err)
	}
	if total != 5 {
		t.Fatalf("total want 5, got %d", total)
	}
	if len(items) != 2 {
		t.Fatalf("page size want 2, got %d", len(items))
	}
}

func TestService_CommentMissingVideoOrUser(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateComment(model.Comment{VideoID: "v1", UserID: "u1", Content: "c"})
	if err == nil {
		t.Fatalf("missing video should fail")
	}
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	_, err = svc.CreateComment(model.Comment{VideoID: "v1", UserID: u.ID, Content: "c"})
	if err == nil {
		t.Fatalf("missing user should fail")
	}
}

func TestService_FollowAndCounts(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	u2, _ := svc.CreateUser(model.User{Nickname: "b"})
	f1, err := svc.Follow(model.Follow{FollowerID: u1.ID, FollowingID: u2.ID})
	if err != nil {
		t.Fatalf("follow: %v", err)
	}
	u1After, _ := svc.store.GetUser(u1.ID)
	u2After, _ := svc.store.GetUser(u2.ID)
	if u1After.Following != 1 {
		t.Fatalf("u1 following want 1, got %d", u1After.Following)
	}
	if u2After.Followers != 1 {
		t.Fatalf("u2 followers want 1, got %d", u2After.Followers)
	}
	_, err = svc.Follow(model.Follow{FollowerID: u1.ID, FollowingID: u2.ID})
	if err == nil {
		t.Fatalf("duplicate follow should fail")
	}
	if err := svc.Unfollow(u1.ID, u2.ID); err != nil {
		t.Fatalf("unfollow: %v", err)
	}
	u1After2, _ := svc.store.GetUser(u1.ID)
	u2After2, _ := svc.store.GetUser(u2.ID)
	if u1After2.Following != 0 {
		t.Fatalf("u1 following after unfollow want 0, got %d", u1After2.Following)
	}
	if u2After2.Followers != 0 {
		t.Fatalf("u2 followers after unfollow want 0, got %d", u2After2.Followers)
	}
	if err := svc.Unfollow(u1.ID, u2.ID); err == nil {
		t.Fatalf("unfollow again should fail")
	}
	// refollow after unfollow
	f2, err := svc.Follow(model.Follow{FollowerID: u1.ID, FollowingID: u2.ID})
	if err != nil {
		t.Fatalf("refollow: %v", err)
	}
	if f2.ID != f1.ID {
		t.Fatalf("refollow should reuse same record")
	}
	u1After3, _ := svc.store.GetUser(u1.ID)
	if u1After3.Following != 1 {
		t.Fatalf("u1 following after refollow want 1, got %d", u1After3.Following)
	}
}

func TestService_FollowSelf(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	_, err := svc.Follow(model.Follow{FollowerID: u1.ID, FollowingID: u1.ID})
	if err == nil {
		t.Fatalf("follow self should fail")
	}
}

func TestService_FollowMissingUser(t *testing.T) {
	svc := newTestService()
	_, err := svc.Follow(model.Follow{FollowerID: "x", FollowingID: "y"})
	if err == nil {
		t.Fatalf("missing follower should fail")
	}
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	_, err = svc.Follow(model.Follow{FollowerID: u.ID, FollowingID: "y"})
	if err == nil {
		t.Fatalf("missing following should fail")
	}
}

func TestService_Stats(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	u2, _ := svc.CreateUser(model.User{Nickname: "b"})
	v1, _ := svc.CreateVideo(model.Video{AuthorID: u1.ID, Title: "v1", Category: "c1", Status: model.VideoStatusPublished})
	v2, _ := svc.CreateVideo(model.Video{AuthorID: u2.ID, Title: "v2", Category: "c1", Status: model.VideoStatusPublished})
	_, _ = svc.CreateVideo(model.Video{AuthorID: u1.ID, Title: "v3", Category: "c2", Status: model.VideoStatusPublished})
	_, _ = svc.CreateLike(model.Like{VideoID: v1.ID, UserID: u2.ID})
	_, _ = svc.CreateLike(model.Like{VideoID: v1.ID, UserID: u1.ID})
	_, _ = svc.CreateLike(model.Like{VideoID: v2.ID, UserID: u1.ID})
	_, _ = svc.Follow(model.Follow{FollowerID: u2.ID, FollowingID: u1.ID})
	_, _ = svc.Follow(model.Follow{FollowerID: u1.ID, FollowingID: u2.ID})
	ov := svc.Overview()
	if ov.Users != 2 {
		t.Fatalf("overview users want 2, got %d", ov.Users)
	}
	if ov.Videos != 3 {
		t.Fatalf("overview videos want 3, got %d", ov.Videos)
	}
	if ov.Likes != 3 {
		t.Fatalf("overview likes want 3, got %d", ov.Likes)
	}
	if ov.Follows != 2 {
		t.Fatalf("overview follows want 2, got %d", ov.Follows)
	}
	topLiked := svc.TopVideosByLikes(2)
	if len(topLiked) != 2 {
		t.Fatalf("top liked want 2, got %d", len(topLiked))
	}
	if topLiked[0].Count != 2 {
		t.Fatalf("top liked first count want 2, got %d", topLiked[0].Count)
	}
	topViewed := svc.TopVideosByViews(1)
	if len(topViewed) != 1 {
		t.Fatalf("top viewed want 1")
	}
	cats := svc.CategoryStats()
	if len(cats) != 2 {
		t.Fatalf("category stats want 2, got %d", len(cats))
	}
	topAuthors := svc.TopAuthorsByFollowers(2)
	if len(topAuthors) != 2 {
		t.Fatalf("top authors want 2, got %d", len(topAuthors))
	}
	if topAuthors[0].Count != 1 {
		t.Fatalf("top authors first count want 1, got %d", topAuthors[0].Count)
	}
}

func TestService_StatsEmpty(t *testing.T) {
	svc := newTestService()
	ov := svc.Overview()
	if ov.Users != 0 || ov.Videos != 0 || ov.Likes != 0 || ov.Comments != 0 || ov.Follows != 0 {
		t.Fatalf("empty overview should be all zero")
	}
	if len(svc.TopVideosByLikes(5)) != 0 {
		t.Fatalf("empty top liked")
	}
	if len(svc.TopVideosByViews(5)) != 0 {
		t.Fatalf("empty top viewed")
	}
	if len(svc.CategoryStats()) != 0 {
		t.Fatalf("empty category stats")
	}
	if len(svc.TopAuthorsByFollowers(5)) != 0 {
		t.Fatalf("empty top authors")
	}
}

func TestService_VideoUpdateAndDelete(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "old"})
	updated, err := svc.UpdateVideo(v.ID, model.Video{Title: "new"})
	if err != nil {
		t.Fatalf("update video: %v", err)
	}
	if updated.Title != "new" {
		t.Fatalf("title want new, got %s", updated.Title)
	}
	if err := svc.DeleteVideo(v.ID); err != nil {
		t.Fatalf("delete video: %v", err)
	}
	if _, err := svc.GetVideo(v.ID); err == nil {
		t.Fatalf("get deleted video should error")
	}
}

func TestService_VideoStatusTransition(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t", Status: model.VideoStatusReviewing})
	v2, err := svc.TransitionVideoStatus(v.ID, model.VideoStatusPublished)
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if v2.Status != model.VideoStatusPublished {
		t.Fatalf("status want published")
	}
	_, err = svc.TransitionVideoStatus(v.ID, model.VideoStatusPublished)
	if err == nil {
		t.Fatalf("same transition should fail")
	}
	_, err = svc.TransitionVideoStatus(v.ID, "bad")
	if err == nil {
		t.Fatalf("bad transition should fail")
	}
}

func TestService_BatchUpdateVideoStatus(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v1, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t1", Status: model.VideoStatusReviewing})
	v2, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t2", Status: model.VideoStatusReviewing})
	count, err := svc.BatchUpdateVideoStatus([]string{v1.ID, v2.ID, "bad-id"}, model.VideoStatusPublished)
	if err != nil {
		t.Fatalf("batch update: %v", err)
	}
	if count != 2 {
		t.Fatalf("updated count want 2, got %d", count)
	}
	_, err = svc.BatchUpdateVideoStatus([]string{v1.ID}, "bad-status")
	if err == nil {
		t.Fatalf("bad status should fail")
	}
}

func TestService_CommentListByVideo(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	for i := 0; i < 3; i++ {
		_, _ = svc.CreateComment(model.Comment{VideoID: v.ID, UserID: u.ID, Content: "msg"})
	}
	items, total, _ := svc.ListCommentsByVideo(v.ID, 1, 10)
	if total != 3 {
		t.Fatalf("total want 3, got %d", total)
	}
	if len(items) != 3 {
		t.Fatalf("len want 3, got %d", len(items))
	}
}

func TestService_FollowersAndFollowing(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	u2, _ := svc.CreateUser(model.User{Nickname: "b"})
	u3, _ := svc.CreateUser(model.User{Nickname: "c"})
	_, _ = svc.Follow(model.Follow{FollowerID: u2.ID, FollowingID: u1.ID})
	_, _ = svc.Follow(model.Follow{FollowerID: u3.ID, FollowingID: u1.ID})
	_, _ = svc.Follow(model.Follow{FollowerID: u1.ID, FollowingID: u2.ID})
	followers, _ := svc.ListFollowers(u1.ID)
	if len(followers) != 2 {
		t.Fatalf("followers want 2, got %d", len(followers))
	}
	following, _ := svc.ListFollowing(u1.ID)
	if len(following) != 1 {
		t.Fatalf("following want 1, got %d", len(following))
	}
}

func TestService_UnfollowNotFollowing(t *testing.T) {
	svc := newTestService()
	u1, _ := svc.CreateUser(model.User{Nickname: "a"})
	u2, _ := svc.CreateUser(model.User{Nickname: "b"})
	if err := svc.Unfollow(u1.ID, u2.ID); err == nil {
		t.Fatalf("unfollow without follow should fail")
	}
}

func TestService_UpdateVideoNotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.UpdateVideo("not-exist", model.Video{Title: "new"})
	if err == nil {
		t.Fatalf("update missing video should fail")
	}
}

func TestService_DeleteVideoNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteVideo("not-exist"); err == nil {
		t.Fatalf("delete missing video should fail")
	}
}

func TestService_GetVideoNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetVideo("not-exist"); err == nil {
		t.Fatalf("get missing video should fail")
	}
}

func TestService_IncrementViewsNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.IncrementVideoViews("not-exist"); err == nil {
		t.Fatalf("increment views missing video should fail")
	}
}

func TestService_TransitionStatusNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.TransitionVideoStatus("not-exist", model.VideoStatusPublished); err == nil {
		t.Fatalf("transition missing video should fail")
	}
}

func TestService_GetCommentNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetComment("not-exist"); err == nil {
		t.Fatalf("get missing comment should fail")
	}
}

func TestService_DeleteCommentNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteComment("not-exist", "u1"); err == nil {
		t.Fatalf("delete missing comment should fail")
	}
}

func TestService_GetUserNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.GetUser("not-exist"); err == nil {
		t.Fatalf("get missing user should fail")
	}
}

func TestService_UpdateUserNotFound(t *testing.T) {
	svc := newTestService()
	if _, err := svc.UpdateUser("not-exist", model.User{Nickname: "new"}); err == nil {
		t.Fatalf("update missing user should fail")
	}
}

func TestService_DeleteUserNotFound(t *testing.T) {
	svc := newTestService()
	if err := svc.DeleteUser("not-exist"); err == nil {
		t.Fatalf("delete missing user should fail")
	}
}

func TestService_ListCommentsEmpty(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t"})
	items, total, err := svc.ListCommentsByVideo(v.ID, 1, 10)
	if err != nil {
		t.Fatalf("list empty comments: %v", err)
	}
	if total != 0 || len(items) != 0 {
		t.Fatalf("empty comments want 0")
	}
}

func TestService_VideoStatusTransitionPublishedToReviewing(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t", Status: model.VideoStatusPublished})
	v2, err := svc.TransitionVideoStatus(v.ID, model.VideoStatusReviewing)
	if err != nil {
		t.Fatalf("published -> reviewing: %v", err)
	}
	if v2.Status != model.VideoStatusReviewing {
		t.Fatalf("status want reviewing")
	}
}

func TestService_VideoStatusTransitionRemovedToReviewing(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t", Status: model.VideoStatusReviewing})
	_, _ = svc.TransitionVideoStatus(v.ID, model.VideoStatusRemoved)
	v3, err := svc.TransitionVideoStatus(v.ID, model.VideoStatusReviewing)
	if err != nil {
		t.Fatalf("removed -> reviewing: %v", err)
	}
	if v3.Status != model.VideoStatusReviewing {
		t.Fatalf("status want reviewing")
	}
}

func TestService_BatchUpdateVideoStatusWithInvalid(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	v, _ := svc.CreateVideo(model.Video{AuthorID: u.ID, Title: "t", Status: model.VideoStatusReviewing})
	count, err := svc.BatchUpdateVideoStatus([]string{v.ID, "bad-id"}, model.VideoStatusPublished)
	if err != nil {
		t.Fatalf("batch with invalid: %v", err)
	}
	if count != 1 {
		t.Fatalf("count want 1, got %d", count)
	}
}

func TestService_ListLikesEmpty(t *testing.T) {
	svc := newTestService()
	items, err := svc.ListLikesByVideo("v1")
	if err != nil {
		t.Fatalf("list empty likes: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("empty likes want 0")
	}
	items, err = svc.ListLikesByUser("u1")
	if err != nil {
		t.Fatalf("list empty likes by user: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("empty likes by user want 0")
	}
}

func TestService_FollowersFollowingEmpty(t *testing.T) {
	svc := newTestService()
	u, _ := svc.CreateUser(model.User{Nickname: "u"})
	followers, err := svc.ListFollowers(u.ID)
	if err != nil {
		t.Fatalf("list empty followers: %v", err)
	}
	if len(followers) != 0 {
		t.Fatalf("empty followers want 0")
	}
	following, err := svc.ListFollowing(u.ID)
	if err != nil {
		t.Fatalf("list empty following: %v", err)
	}
	if len(following) != 0 {
		t.Fatalf("empty following want 0")
	}
}
