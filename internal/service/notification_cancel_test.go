package service

import (
	"context"
	"errors"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
	"testing"
)

func TestNotificationStopsRetryWhenRequestIsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	var actionCtx context.Context
	scheduler := worker.NewNotificationScheduler(3, func(callCtx context.Context) error {
		actionCtx = callCtx
		calls++
		if calls == 1 {
			cancel()
			return errors.New("gateway busy")
		}
		return nil
	})
	tracker := store.NewTaskTracker()
	result := <-NewNotificationService(tracker, scheduler).Dispatch(ctx, "notify-3")
	if !errors.Is(result.Err, context.Canceled) {
		t.Fatalf("dispatch err=%v, want context.Canceled", result.Err)
	}
	if scheduler.Calls() != 1 {
		t.Fatalf("gateway calls=%d, want 1", scheduler.Calls())
	}
	if !errors.Is(actionCtx.Err(), context.Canceled) {
		t.Fatal("gateway context remained active after request cancellation")
	}
	if result.Task.State != "canceled" {
		t.Fatalf("task state=%q, want canceled", result.Task.State)
	}
	if tracker.Active() != 0 {
		t.Fatalf("active tasks=%d, want 0", tracker.Active())
	}
}
