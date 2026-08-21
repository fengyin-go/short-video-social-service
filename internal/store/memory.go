package store

import (
	"sync"

	"shortvideo/internal/model"
)

type MemoryStore struct {
	mu        sync.RWMutex
	users     map[string]*model.User
	videos    map[string]*model.Video
	likes     map[string]*model.Like
	comments  map[string]*model.Comment
	follows   map[string]*model.Follow
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:    make(map[string]*model.User),
		videos:   make(map[string]*model.Video),
		likes:    make(map[string]*model.Like),
		comments: make(map[string]*model.Comment),
		follows:  make(map[string]*model.Follow),
	}
}

var _ Store = (*MemoryStore)(nil)
