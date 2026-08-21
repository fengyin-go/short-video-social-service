package worker

import "sync"

type Publisher struct {
	mu             sync.Mutex
	calls, effects int
	seen           map[string]bool
}

func NewPublisher() *Publisher { return &Publisher{seen: make(map[string]bool)} }
func (p *Publisher) Send(key string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	p.effects++
	p.seen[key] = true
	if p.calls == 1 {
		return errReceiptLost{}
	}
	return nil
}

type errReceiptLost struct{}

func (errReceiptLost) Error() string { return "publish receipt lost" }
func (p *Publisher) Effects() int    { p.mu.Lock(); defer p.mu.Unlock(); return p.effects }
