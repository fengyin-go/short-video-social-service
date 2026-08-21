package service

import (
	"context"
	"errors"
	"testing"

	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

func TestExportStopsAfterCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	attempts := 0
	var actionCtx context.Context
	runner := worker.NewExportWorker(3, func(callCtx context.Context, _ string) error {
		actionCtx = callCtx
		attempts++
		if attempts == 1 {
			cancel()
			return errors.New("transcoder temporarily unavailable")
		}
		return nil
	})
	jobs := store.NewExportStore()
	svc := NewExportService(jobs, runner)

	err := svc.Export(ctx, "export-1", "video-9")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled export returned %v, want context.Canceled", err)
	}
	if attempts != 1 {
		t.Fatalf("transcoder called %d times after cancellation, want 1", attempts)
	}
	if !errors.Is(actionCtx.Err(), context.Canceled) {
		t.Fatalf("transcoder context remained active after caller cancellation")
	}
	job, ok := jobs.Get("export-1")
	if !ok {
		t.Fatal("export job disappeared")
	}
	if job.State != model.ExportCanceled || job.Attempts != 1 {
		t.Fatalf("stored job = state %q attempts %d, want canceled/1", job.State, job.Attempts)
	}
}
