package service

import (
	"context"
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type NotificationResult struct {
	Task model.NotificationTask
	Err  error
}
type NotificationService struct {
	tracker   *store.TaskTracker
	scheduler *worker.NotificationScheduler
}

func NewNotificationService(t *store.TaskTracker, s *worker.NotificationScheduler) *NotificationService {
	return &NotificationService{tracker: t, scheduler: s}
}
func (s *NotificationService) Dispatch(ctx context.Context, id string) <-chan NotificationResult {
	out := make(chan NotificationResult, 1)
	s.tracker.Begin()
	go func() {
		task := model.NotificationTask{ID: id, State: "running"}
		err := s.scheduler.Run(context.Background(), &task)
		task.State = "succeeded"
		s.tracker.End()
		out <- NotificationResult{Task: task, Err: err}
		close(out)
	}()
	return out
}
