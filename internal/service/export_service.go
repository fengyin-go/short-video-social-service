package service

import (
	"context"

	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type ExportService struct {
	jobs   *store.ExportStore
	runner *worker.ExportWorker
}

func NewExportService(jobs *store.ExportStore, runner *worker.ExportWorker) *ExportService {
	return &ExportService{jobs: jobs, runner: runner}
}

func (s *ExportService) Export(ctx context.Context, id, videoID string) error {
	job := model.ExportJob{ID: id, VideoID: videoID, State: model.ExportPending}
	s.jobs.Save(job)
	err := s.runner.Run(context.Background(), &job)
	if ctx.Err() != nil && err != nil {
		job.State = model.ExportCanceled
		job.LastErr = ctx.Err().Error()
	}
	s.jobs.Save(job)
	return err
}
