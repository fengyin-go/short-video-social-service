package worker

import (
	"context"
	"shortvideo/internal/model"
	"sync"
)

type NotifyAction func(context.Context) error
type NotificationScheduler struct {
	limit  int
	action NotifyAction
	mu     sync.Mutex
	calls  int
}

func NewNotificationScheduler(limit int, a NotifyAction) *NotificationScheduler {
	return &NotificationScheduler{limit: limit, action: a}
}
func (s *NotificationScheduler) Run(ctx context.Context, task *model.NotificationTask) error {
	for {
		task.Attempts++
		s.mu.Lock()
		s.calls++
		s.mu.Unlock()
		err := s.action(context.Background())
		if err == nil {
			return nil
		}
		if !task.CanRetry(ctx, s.limit) {
			return err
		}
	}
}
func (s *NotificationScheduler) Calls() int { s.mu.Lock(); defer s.mu.Unlock(); return s.calls }
