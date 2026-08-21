package worker

import (
	"context"
	"fmt"
)

type ModerationResult struct {
	VideoID string
	Allowed bool
}

type ModerationWorker struct{}

func NewModerationWorker() *ModerationWorker { return &ModerationWorker{} }

func (w *ModerationWorker) Review(ctx context.Context, videos []string) (<-chan ModerationResult, <-chan error) {
	results := make(chan ModerationResult)
	errs := make(chan error, 1)
	go func() {
		for _, id := range videos {
			if id == "blocked" {
				errs <- fmt.Errorf("video %s rejected", id)
				return
			}
			select {
			case results <- ModerationResult{VideoID: id, Allowed: true}:
			case <-ctx.Done():
				return
			}
		}
		close(results)
		close(errs)
	}()
	return results, errs
}
