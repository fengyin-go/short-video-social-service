package model

import "context"

const (
	ExportPending   = "pending"
	ExportRunning   = "running"
	ExportRetrying  = "retrying"
	ExportCompleted = "completed"
	ExportCanceled  = "canceled"
)

type ExportJob struct {
	ID       string
	VideoID  string
	State    string
	Attempts int
	LastErr  string
}

func (j *ExportJob) CanRetry(_ context.Context, limit int) bool {
	if j.State == ExportCompleted {
		return false
	}
	return j.Attempts < limit
}
