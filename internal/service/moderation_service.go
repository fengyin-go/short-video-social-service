package service

import (
	"context"

	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type ModerationService struct {
	store  *store.ModerationStore
	worker *worker.ModerationWorker
}

func NewModerationService(st *store.ModerationStore, w *worker.ModerationWorker) *ModerationService {
	return &ModerationService{store: st, worker: w}
}

func (s *ModerationService) ReviewBatch(ctx context.Context, id string, videos []string) ([]string, error) {
	batch := model.ModerationBatch{ID: id, State: model.ModerationRunning, Expected: len(videos)}
	results, _ := s.worker.Review(ctx, videos)
	for {
		select {
		case result, ok := <-results:
			if !ok {
				batch.Finalize()
				s.store.Save(batch)
				return batch.Accepted, nil
			}
			batch.Reviewed++
			if result.Allowed {
				batch.Accepted = append(batch.Accepted, result.VideoID)
			}
		case <-ctx.Done():
			s.store.Save(batch)
			return batch.Accepted, ctx.Err()
		}
	}
}
