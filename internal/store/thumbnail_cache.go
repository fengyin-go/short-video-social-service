package store

import (
	"shortvideo/internal/model"
	"sync"
)

type ThumbnailCache struct {
	mu    sync.Mutex
	items map[string]*model.Thumbnail
}

func NewThumbnailCache() *ThumbnailCache {
	return &ThumbnailCache{items: make(map[string]*model.Thumbnail)}
}
func (c *ThumbnailCache) Start(id string) *model.Thumbnail {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &model.Thumbnail{VideoID: id}
	c.items[id] = t
	return t
}
func (c *ThumbnailCache) Put(t *model.Thumbnail) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[t.VideoID] = t
}
func (c *ThumbnailCache) Get(id string) (*model.Thumbnail, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t, ok := c.items[id]
	return t, ok
}
func (c *ThumbnailCache) Delete(id string) { c.mu.Lock(); defer c.mu.Unlock(); delete(c.items, id) }
