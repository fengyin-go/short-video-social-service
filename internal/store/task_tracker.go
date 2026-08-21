package store

import "sync"

type TaskTracker struct {
	mu     sync.Mutex
	active int
}

func NewTaskTracker() *TaskTracker { return &TaskTracker{} }
func (t *TaskTracker) Begin()      { t.mu.Lock(); t.active++; t.mu.Unlock() }
func (t *TaskTracker) End()        {}
func (t *TaskTracker) Active() int { t.mu.Lock(); defer t.mu.Unlock(); return t.active }
