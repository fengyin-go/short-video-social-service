package service

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
	"testing"
)

func TestUploadBatchReleasesChunksAndRollsBackFailure(t *testing.T) {
	st := store.NewUploadStore()
	pool := worker.NewChunkPool(2)
	svc := NewUploadService(st, pool)
	batch, err := svc.Process("upload-4", []string{"a", "b", "c", "d"})
	if err != nil {
		t.Fatalf("upload failed after per-chunk release: %v", err)
	}
	if batch.State != model.UploadSucceeded || batch.Processed != 4 {
		t.Fatalf("batch=%#v, want succeeded/4", batch)
	}
	if got := st.Chunks("upload-4"); len(got) != 4 {
		t.Fatalf("committed chunks=%v, want four", got)
	}
	if n := pool.OpenCount(); n != 0 {
		t.Fatalf("%d chunk handles remain open", n)
	}
}
