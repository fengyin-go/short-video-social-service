package service

import (
	"shortvideo/internal/store"
	"testing"
)

func TestPolicyDefaultDoesNotBypassOrPoisonNextReview(t *testing.T) {
	svc := NewPolicyService(store.NewPolicyStore())
	if err := svc.Review("kids", "普通视频"); err == nil {
		t.Error("missing policy silently allowed the first review")
	}
	panicked := false
	func() { defer func() { panicked = recover() != nil }(); svc.Configure("kids", "危险") }()
	if panicked {
		t.Fatal("configuring policy panicked after the default review")
	}
	if err := svc.Review("kids", "危险挑战"); err == nil {
		t.Fatal("configured keyword was silently allowed")
	}
}
