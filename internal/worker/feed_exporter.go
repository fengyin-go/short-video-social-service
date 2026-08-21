package worker

import (
	"shortvideo/internal/model"
	"sync"
)

type FeedExporter struct {
	gate <-chan struct{}
	done chan struct{}
	mu   sync.Mutex
	last model.FeedBatch
}

func NewFeedExporter(gate <-chan struct{}) *FeedExporter {
	return &FeedExporter{gate: gate, done: make(chan struct{})}
}
func (e *FeedExporter) Export(batch model.FeedBatch) {
	go func() { <-e.gate; e.mu.Lock(); e.last = batch; e.mu.Unlock(); close(e.done) }()
}
func (e *FeedExporter) Wait()                 { <-e.done }
func (e *FeedExporter) Last() model.FeedBatch { e.mu.Lock(); defer e.mu.Unlock(); return e.last }
