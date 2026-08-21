package service

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type PublishService struct {
	store     *store.PublishStore
	publisher *worker.Publisher
	list      map[string]model.PublishJob
}

func NewPublishService(st *store.PublishStore, p *worker.Publisher) *PublishService {
	return &PublishService{store: st, publisher: p, list: make(map[string]model.PublishJob)}
}
func (s *PublishService) Run(id string) {
	first := model.NewPublishJob(id)
	s.store.Save(first)
	_ = s.publisher.Send(first.Key)
	retry := first.Retry()
	_ = s.publisher.Send(retry.Key)
	retry.State = "succeeded"
	s.store.Save(retry)
	stale := first
	stale.State = "running"
	s.store.Save(stale)
	s.list[id] = stale
}
func (s *PublishService) Detail(id string) model.PublishJob { return s.store.Get(id) }
func (s *PublishService) Listed(id string) model.PublishJob { return s.list[id] }
