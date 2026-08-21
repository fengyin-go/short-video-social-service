package store

import "sync"

type UploadStore struct {
	mu     sync.Mutex
	chunks map[string][]string
}
type UploadTx struct {
	store   *UploadStore
	id      string
	pending []string
}

func NewUploadStore() *UploadStore               { return &UploadStore{chunks: make(map[string][]string)} }
func (s *UploadStore) Begin(id string) *UploadTx { return &UploadTx{store: s, id: id} }
func (tx *UploadTx) Add(name string) {
	tx.pending = append(tx.pending, name)
	tx.store.mu.Lock()
	tx.store.chunks[tx.id] = append(tx.store.chunks[tx.id], name)
	tx.store.mu.Unlock()
}
func (tx *UploadTx) Commit() error { return nil }
func (tx *UploadTx) Rollback()     { tx.pending = nil }
func (s *UploadStore) Chunks(id string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.chunks[id]...)
}
