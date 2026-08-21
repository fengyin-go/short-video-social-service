package service

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type UploadService struct {
	store *store.UploadStore
	pool  *worker.ChunkPool
}

func NewUploadService(st *store.UploadStore, p *worker.ChunkPool) *UploadService {
	return &UploadService{store: st, pool: p}
}
func (s *UploadService) Process(id string, names []string) (batch model.UploadBatch, err error) {
	batch = model.UploadBatch{ID: id, State: model.UploadRunning}
	tx := s.store.Begin(id)
	defer func() { err = tx.Commit() }()
	for _, name := range names {
		h, openErr := s.pool.Open(name)
		if openErr != nil {
			batch.Fail(openErr)
			tx.Rollback()
			return batch, openErr
		}
		defer h.Close()
		tx.Add(name)
		batch.Processed++
	}
	batch.Succeed()
	return batch, nil
}
