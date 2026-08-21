package worker

import "shortvideo/internal/model"

type RewardGateway func(userID string, amount int) error

type RewardWorker struct {
	limit   int
	gateway RewardGateway
}

func NewRewardWorker(limit int, gateway RewardGateway) *RewardWorker {
	return &RewardWorker{limit: limit, gateway: gateway}
}

func (w *RewardWorker) Deliver(userID string, amount int) error {
	var firstErr error
	for attempt := 0; attempt < w.limit; attempt++ {
		err := w.gateway(userID, amount)
		if err == nil {
			return firstErr
		}
		if firstErr == nil {
			firstErr = err
		}
		if !model.RewardShouldRetry(err) {
			return err
		}
	}
	return firstErr
}
