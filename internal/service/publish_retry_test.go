package service

import (
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
	"testing"
)

func TestPublishRetryRejectsStaleCallbackAndDuplicateEffect(t *testing.T) {
	st := store.NewPublishStore()
	pub := worker.NewPublisher()
	svc := NewPublishService(st, pub)
	svc.Run("publish-8")
	if pub.Effects() != 1 {
		t.Fatalf("external publish effects=%d, want 1", pub.Effects())
	}
	detail, list := svc.Detail("publish-8"), svc.Listed("publish-8")
	if detail.State != "succeeded" || detail.Version != 2 {
		t.Fatalf("detail regressed to %#v", detail)
	}
	if list.State != detail.State || list.Version != detail.Version {
		t.Fatalf("list %#v disagrees with detail %#v", list, detail)
	}
}
