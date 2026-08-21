package store

import (
	"sync"

	"shortvideo/internal/model"
)

type ModerationStore struct {
	mu      sync.Mutex
	batches map[string]model.ModerationBatch
}

func NewModerationStore() *ModerationStore {
	return &ModerationStore{batches: make(map[string]model.ModerationBatch)}
}

func (s *ModerationStore) Save(batch model.ModerationBatch) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batches[batch.ID] = batch
}

func (s *ModerationStore) Get(id string) model.ModerationBatch {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.batches[id]
}
