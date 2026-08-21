package service

import (
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type RewardService struct {
	ledger *store.RewardLedger
	worker *worker.RewardWorker
}

func NewRewardService(ledger *store.RewardLedger, w *worker.RewardWorker) *RewardService {
	return &RewardService{ledger: ledger, worker: w}
}

func (s *RewardService) Settle(userID string, amount int) error {
	tx := s.ledger.Begin(userID)
	tx.Credit(amount)
	err := s.worker.Deliver(userID, amount)
	tx.Commit()
	return err
}
