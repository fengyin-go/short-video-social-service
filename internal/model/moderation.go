package model

const (
	ModerationRunning = "running"
	ModerationDone    = "done"
	ModerationFailed  = "failed"
)

type ModerationBatch struct {
	ID       string
	State    string
	Expected int
	Reviewed int
	Rejected int
	Accepted []string
}

func (b *ModerationBatch) Finalize() {
	if b.Reviewed == b.Expected {
		b.State = ModerationDone
	}
}
