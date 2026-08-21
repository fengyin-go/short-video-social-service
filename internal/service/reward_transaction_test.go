package service

import (
	"errors"
	"testing"

	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

func TestRewardSettlementSeparatesRejectionFromRetry(t *testing.T) {
	ledger := store.NewRewardLedger()
	rejectCalls := 0
	rejectWorker := worker.NewRewardWorker(3, func(string, int) error {
		rejectCalls++
		if rejectCalls == 1 {
			return model.BusinessRewardError("creator is not eligible")
		}
		return nil
	})
	err := NewRewardService(ledger, rejectWorker).Settle("creator-a", 80)
	if err == nil || rejectCalls != 1 {
		t.Fatalf("business rejection returned err=%v calls=%d, want error and one call", err, rejectCalls)
	}
	if got := ledger.Balance("creator-a"); got != 0 {
		t.Fatalf("rejected reward left balance %d, want 0", got)
	}

	temporaryCalls := 0
	temporaryWorker := worker.NewRewardWorker(3, func(string, int) error {
		temporaryCalls++
		if temporaryCalls == 1 {
			return model.TemporaryRewardError("gateway busy")
		}
		return nil
	})
	err = NewRewardService(ledger, temporaryWorker).Settle("creator-b", 120)
	if err != nil || temporaryCalls != 2 {
		t.Fatalf("temporary failure returned err=%v calls=%d, want success after two calls", err, temporaryCalls)
	}
	if got := ledger.Balance("creator-b"); got != 120 {
		t.Fatalf("retried reward balance = %d, want 120", got)
	}
	var typed *model.RewardError
	if !errors.As(model.BusinessRewardError("x"), &typed) {
		t.Fatal("reward error type was lost")
	}
}
