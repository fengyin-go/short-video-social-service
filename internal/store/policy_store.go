package store

import "shortvideo/internal/model"

type PolicyStore struct {
	policies map[string]*model.KeywordPolicy
}

func NewPolicyStore() *PolicyStore                                     { return &PolicyStore{} }
func (s *PolicyStore) Put(channel string, policy *model.KeywordPolicy) { s.policies[channel] = policy }
func (s *PolicyStore) Get(channel string) *model.KeywordPolicy         { return s.policies[channel] }
