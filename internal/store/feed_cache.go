package store

import (
	"shortvideo/internal/model"
	"sync"
)

type FeedCache struct {
	mu      sync.Mutex
	batches map[string]model.FeedBatch
}

func NewFeedCache() *FeedCache { return &FeedCache{batches: make(map[string]model.FeedBatch)} }
func (c *FeedCache) Put(batch model.FeedBatch) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.batches[batch.ID] = batch
}
func (c *FeedCache) Get(id string) model.FeedBatch {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.batches[id]
}
