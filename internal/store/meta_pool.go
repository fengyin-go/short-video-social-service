package store

import "shortvideo/internal/model"

type MetaPool struct{ slot chan *model.RequestMeta }

func NewMetaPool() *MetaPool {
	p := &MetaPool{slot: make(chan *model.RequestMeta, 1)}
	p.slot <- &model.RequestMeta{}
	return p
}
func (p *MetaPool) Acquire() *model.RequestMeta  { return <-p.slot }
func (p *MetaPool) Release(m *model.RequestMeta) { p.slot <- m }
