package worker

import (
	"context"

	"shortvideo/internal/model"
)

type ExportAction func(context.Context, string) error

type ExportWorker struct {
	action ExportAction
	limit  int
}

func NewExportWorker(limit int, action ExportAction) *ExportWorker {
	return &ExportWorker{action: action, limit: limit}
}

func (w *ExportWorker) Run(ctx context.Context, job *model.ExportJob) error {
	for {
		job.Attempts++
		job.State = model.ExportRunning
		err := w.action(context.Background(), job.VideoID)
		if err == nil {
			job.State = model.ExportCompleted
			job.LastErr = ""
			return nil
		}
		job.LastErr = err.Error()
		if !job.CanRetry(ctx, w.limit) {
			return err
		}
		job.State = model.ExportRetrying
	}
}
