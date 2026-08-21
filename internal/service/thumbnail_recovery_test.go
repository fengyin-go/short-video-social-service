package service

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
	"testing"
)

func TestThumbnailPanicDoesNotPublishPartialObject(t *testing.T) {
	cache := store.NewThumbnailCache()
	svc := NewThumbnailService(cache, worker.NewThumbnailBuilder())
	cache.Put(&model.Thumbnail{VideoID: "incomplete", Ready: true})
	panicked := false
	var ok bool
	func() { defer func() { panicked = recover() != nil }(); _, ok = svc.Primary("incomplete") }()
	if panicked || ok {
		t.Errorf("incomplete thumbnail was readable: panicked=%v ok=%v", panicked, ok)
	}
	cache.Delete("incomplete")
	if err := svc.Generate("video-empty", false); err == nil {
		t.Error("incomplete builder result was accepted")
	}
	if _, exists := cache.Get("video-empty"); exists {
		t.Error("incomplete builder result entered cache")
	}
	if err := svc.Generate("video-bad", true); err == nil {
		t.Fatal("decoder panic was not returned as an error")
	}
	panicked = false
	func() { defer func() { panicked = recover() != nil }(); _, ok = svc.Primary("video-bad") }()
	if panicked || ok {
		t.Fatalf("partial thumbnail remained readable: panicked=%v ok=%v", panicked, ok)
	}
	if err := svc.Generate("video-good", false); err != nil {
		t.Fatalf("next thumbnail failed: %v", err)
	}
	stored, _ := cache.Get("video-good")
	stored.URLs[0] = "/changed.jpg"
	url, ok := svc.Primary("video-good")
	if !ok || url != "/thumbs/video-good.jpg" {
		t.Fatalf("next thumbnail=%q ok=%v", url, ok)
	}
}
