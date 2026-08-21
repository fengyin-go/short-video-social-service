package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

func TestModerationBatchClosesAfterRejectedVideo(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	st := store.NewModerationStore()
	svc := NewModerationService(st, worker.NewModerationWorker())

	accepted, err := svc.ReviewBatch(ctx, "batch-7", []string{"video-a", "blocked", "video-c"})
	if err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("review returned %v, want rejection without waiting for deadline", err)
	}
	if len(accepted) != 2 || accepted[0] != "video-a" || accepted[1] != "video-c" {
		t.Fatalf("accepted videos = %v, want both valid videos", accepted)
	}
	batch := st.Get("batch-7")
	if batch.State != model.ModerationFailed || batch.Reviewed != 3 || batch.Rejected != 1 {
		t.Fatalf("stored batch = %#v, want failed with all three reviewed", batch)
	}
	accepted[0] = "changed-by-caller"
	if got := st.Get("batch-7").Accepted[0]; got != "video-a" {
		t.Fatalf("stored accepted list was changed through returned slice: %q", got)
	}
}
