package service

import (
	"sort"

	"shortvideo/internal/model"
)

type VideoRankItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Count int    `json:"count"`
}

type UserRankItem struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
	Count    int    `json:"count"`
}

type CategoryStat struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}

type OverviewStat struct {
	Users    int `json:"users"`
	Videos   int `json:"videos"`
	Likes    int `json:"likes"`
	Comments int `json:"comments"`
	Follows  int `json:"follows"`
}

func (s *Service) TopVideosByLikes(n int) []VideoRankItem {
	all := s.store.ListVideos()
	sort.Slice(all, func(i, j int) bool {
		return all[i].Likes > all[j].Likes
	})
	if n > len(all) {
		n = len(all)
	}
	res := make([]VideoRankItem, 0, n)
	for i := 0; i < n; i++ {
		res = append(res, VideoRankItem{ID: all[i].ID, Title: all[i].Title, Count: all[i].Likes})
	}
	return res
}

func (s *Service) TopVideosByViews(n int) []VideoRankItem {
	all := s.store.ListVideos()
	sort.Slice(all, func(i, j int) bool {
		return all[i].Views > all[j].Views
	})
	if n > len(all) {
		n = len(all)
	}
	res := make([]VideoRankItem, 0, n)
	for i := 0; i < n; i++ {
		res = append(res, VideoRankItem{ID: all[i].ID, Title: all[i].Title, Count: all[i].Views})
	}
	return res
}

func (s *Service) CategoryStats() []CategoryStat {
	all := s.store.ListVideos()
	m := make(map[string]int)
	for _, v := range all {
		m[v.Category]++
	}
	res := make([]CategoryStat, 0, len(m))
	for k, v := range m {
		res = append(res, CategoryStat{Category: k, Count: v})
	}
	sort.Slice(res, func(i, j int) bool {
		return res[i].Category < res[j].Category
	})
	return res
}

func (s *Service) TopAuthorsByFollowers(n int) []UserRankItem {
	all := s.store.ListUsers()
	sort.Slice(all, func(i, j int) bool {
		return all[i].Followers > all[j].Followers
	})
	if n > len(all) {
		n = len(all)
	}
	res := make([]UserRankItem, 0, n)
	for i := 0; i < n; i++ {
		res = append(res, UserRankItem{ID: all[i].ID, Nickname: all[i].Nickname, Count: all[i].Followers})
	}
	return res
}

func (s *Service) Overview() OverviewStat {
	return OverviewStat{
		Users:    len(s.store.ListUsers()),
		Videos:   len(s.store.ListVideos()),
		Likes:    len(s.store.ListLikes()),
		Comments: len(s.store.ListComments()),
		Follows:  len(s.store.ListFollows()),
	}
}

type AuthorVideoStat struct {
	AuthorID string `json:"author_id"`
	Nickname string `json:"nickname"`
	Count    int    `json:"count"`
}

func (s *Service) AuthorVideoStats() []AuthorVideoStat {
	users := s.store.ListUsers()
	res := make([]AuthorVideoStat, 0, len(users))
	for _, u := range users {
		count := 0
		for _, v := range s.store.ListVideos() {
			if v.AuthorID == u.ID {
				count++
			}
		}
		res = append(res, AuthorVideoStat{AuthorID: u.ID, Nickname: u.Nickname, Count: count})
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Count == res[j].Count {
			return res[i].Nickname < res[j].Nickname
		}
		return res[i].Count > res[j].Count
	})
	return res
}

func (s *Service) VideoStatusStats() map[string]int {
	m := make(map[string]int)
	for _, v := range s.store.ListVideos() {
		m[v.Status]++
	}
	return m
}

func (s *Service) FollowerCount(userID string) int {
	count := 0
	for _, f := range s.store.ListFollows() {
		if f.FollowingID == userID && f.Status == model.FollowStatusFollowing {
			count++
		}
	}
	return count
}

func (s *Service) FollowingCount(userID string) int {
	count := 0
	for _, f := range s.store.ListFollows() {
		if f.FollowerID == userID && f.Status == model.FollowStatusFollowing {
			count++
		}
	}
	return count
}
