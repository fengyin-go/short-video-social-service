package service

import (
	"shortvideo/internal/model"
	"shortvideo/internal/store"
	"shortvideo/internal/worker"
)

type FeedExportService struct {
	cache    *store.FeedCache
	exporter *worker.FeedExporter
}

func NewFeedExportService(c *store.FeedCache, e *worker.FeedExporter) *FeedExportService {
	return &FeedExportService{cache: c, exporter: e}
}
func (s *FeedExportService) Submit(id string, items [][]byte) model.FeedBatch {
	b := model.FeedBatch{ID: id, Items: items}
	s.cache.Put(b)
	s.exporter.Export(b)
	return b
}
