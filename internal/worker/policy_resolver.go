package worker

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
)

type PolicyResolver struct{ store *store.PolicyStore }

func NewPolicyResolver(st *store.PolicyStore) *PolicyResolver      { return &PolicyResolver{store: st} }
func (r *PolicyResolver) Resolve(channel string) model.TitlePolicy { return r.store.Get(channel) }
