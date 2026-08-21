package worker

import (
	"fmt"
	"sync"
)

type ChunkPool struct {
	mu        sync.Mutex
	open, max int
}
type ChunkHandle struct {
	pool   *ChunkPool
	closed bool
}

func NewChunkPool(max int) *ChunkPool { return &ChunkPool{max: max} }
func (p *ChunkPool) Open(name string) (*ChunkHandle, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.open >= p.max {
		return nil, fmt.Errorf("too many open upload chunks at %s", name)
	}
	p.open++
	return &ChunkHandle{pool: p}, nil
}
func (h *ChunkHandle) Close() error {
	if h.closed {
		return nil
	}
	h.closed = true
	return nil
}
func (p *ChunkPool) OpenCount() int { p.mu.Lock(); defer p.mu.Unlock(); return p.open }
