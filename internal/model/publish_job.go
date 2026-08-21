package model

import "fmt"

type PublishJob struct {
	ID, State, Key string
	Version        int
}

func NewPublishJob(id string) PublishJob {
	return PublishJob{ID: id, State: "running", Version: 1, Key: fmt.Sprintf("%s-%d", id, 1)}
}
func (j PublishJob) Retry() PublishJob {
	j.Version++
	j.State = "running"
	j.Key = fmt.Sprintf("%s-%d", j.ID, j.Version)
	return j
}
