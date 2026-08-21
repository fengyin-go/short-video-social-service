package service

import (
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
	"testing"
)

func TestRequestMetadataDoesNotLeakAcrossPoolReuse(t *testing.T) {
	gate := make(chan struct{})
	audit := worker.NewRequestAudit(gate)
	svc := NewIdentityService(store.NewMetaPool(), audit)
	first, firstErr := svc.Handle("alice", "team-a", true)
	second, secondErr := svc.Handle("bob", "", false)
	close(gate)
	audit.Wait()
	if firstErr != nil || first.UserID != "alice" || first.Tenant != "team-a" {
		t.Fatalf("first response=%#v", first)
	}
	if secondErr == nil || second.UserID != "" || second.Tenant != "" {
		t.Fatalf("missing-tenant request returned response=%#v err=%v", second, secondErr)
	}
	logged := audit.Last()
	if logged.UserID != "alice" || logged.Tenant != "team-a" {
		t.Fatalf("first audit changed after reuse: %#v", logged)
	}
	if pooled := svc.Pooled(); pooled.UserID != "" || pooled.Tenant != "" {
		t.Fatalf("released pool object still contains identity: %#v", pooled)
	}
}
