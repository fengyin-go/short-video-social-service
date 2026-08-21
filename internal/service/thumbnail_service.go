package service

import (
	"fmt"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type ThumbnailService struct {
	cache   *store.ThumbnailCache
	builder *worker.ThumbnailBuilder
}

func NewThumbnailService(c *store.ThumbnailCache, b *worker.ThumbnailBuilder) *ThumbnailService {
	return &ThumbnailService{cache: c, builder: b}
}
func (s *ThumbnailService) Generate(id string, fail bool) (err error) {
	target := s.cache.Start(id)
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("thumbnail build failed: %v", rec)
		}
	}()
	s.builder.Build(target, fail)
	s.cache.Put(target)
	return nil
}
func (s *ThumbnailService) Primary(id string) (string, bool) {
	t, ok := s.cache.Get(id)
	if !ok || !t.Complete() {
		return "", false
	}
	return t.Primary()
}
