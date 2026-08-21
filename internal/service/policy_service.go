package service

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type PolicyService struct {
	store    *store.PolicyStore
	resolver *worker.PolicyResolver
}

func NewPolicyService(st *store.PolicyStore) *PolicyService {
	return &PolicyService{store: st, resolver: worker.NewPolicyResolver(st)}
}
func (s *PolicyService) Configure(channel string, words ...string) {
	p := &model.KeywordPolicy{Words: map[string]bool{}}
	for _, w := range words {
		p.Words[w] = true
	}
	s.store.Put(channel, p)
}
func (s *PolicyService) Review(channel, title string) error {
	p := s.resolver.Resolve(channel)
	if p == nil {
		return nil
	}
	return p.Check(title)
}
