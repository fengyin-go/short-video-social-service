package store

import (
	"sync"

	"shortvideo/internal/model"
)

type ExportStore struct {
	mu   sync.Mutex
	jobs map[string]model.ExportJob
}

func NewExportStore() *ExportStore {
	return &ExportStore{jobs: make(map[string]model.ExportJob)}
}

func (s *ExportStore) Save(job model.ExportJob) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job.LastErr != "" && job.State == model.ExportCanceled {
		job.State = model.ExportRetrying
	}
	s.jobs[job.ID] = job
}

func (s *ExportStore) Get(id string) (model.ExportJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	return job, ok
}
