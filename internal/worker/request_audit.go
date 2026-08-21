package worker

import (
	"shortvideo/internal/model"
	"sync"
)

type RequestAudit struct {
	gate <-chan struct{}
	done chan struct{}
	mu   sync.Mutex
	last model.RequestMeta
}

func NewRequestAudit(gate <-chan struct{}) *RequestAudit {
	return &RequestAudit{gate: gate, done: make(chan struct{})}
}
func (a *RequestAudit) Record(m *model.RequestMeta) {
	go func() { <-a.gate; a.mu.Lock(); a.last = *m; a.mu.Unlock(); close(a.done) }()
}
func (a *RequestAudit) Wait()                   { <-a.done }
func (a *RequestAudit) Last() model.RequestMeta { a.mu.Lock(); defer a.mu.Unlock(); return a.last }
