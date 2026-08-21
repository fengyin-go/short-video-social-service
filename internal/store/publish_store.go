package store

import (
	"shortvideo/internal/model"
	"sync"
)

type PublishStore struct {
	mu   sync.Mutex
	jobs map[string]model.PublishJob
}

func NewPublishStore() *PublishStore { return &PublishStore{jobs: make(map[string]model.PublishJob)} }
func (s *PublishStore) Save(j model.PublishJob) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[j.ID] = j
	return true
}
func (s *PublishStore) Get(id string) model.PublishJob {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.jobs[id]
}
