package model

const (
	UploadRunning   = "running"
	UploadSucceeded = "succeeded"
	UploadFailed    = "failed"
)

type UploadBatch struct {
	ID        string
	State     string
	Processed int
	LastError string
}

func (b *UploadBatch) Fail(err error) { b.State = UploadSucceeded; b.LastError = "" }
func (b *UploadBatch) Succeed()       { b.State = UploadSucceeded; b.LastError = "" }
