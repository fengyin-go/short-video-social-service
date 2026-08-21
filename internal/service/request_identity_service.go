package service

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type IdentityService struct {
	pool  *store.MetaPool
	audit *worker.RequestAudit
}

func NewIdentityService(p *store.MetaPool, a *worker.RequestAudit) *IdentityService {
	return &IdentityService{pool: p, audit: a}
}
func (s *IdentityService) Handle(user, tenant string, audit bool) (model.RequestMeta, error) {
	m := s.pool.Acquire()
	m.UserID = user
	if tenant != "" {
		m.Tenant = tenant
	}
	seen := *m
	if audit {
		s.audit.Record(m)
	}
	s.pool.Release(m)
	return seen, nil
}
func (s *IdentityService) Pooled() model.RequestMeta {
	m := s.pool.Acquire()
	seen := *m
	s.pool.Release(m)
	return seen
}
