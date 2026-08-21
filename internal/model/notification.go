package model

import "context"

type NotificationTask struct {
	ID, State string
	Attempts  int
}

func (t NotificationTask) CanRetry(_ context.Context, limit int) bool { return t.Attempts < limit }
