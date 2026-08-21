package store

import "sync"

type RewardLedger struct {
	mu       sync.Mutex
	balances map[string]int
}

type RewardTx struct {
	ledger *RewardLedger
	userID string
	amount int
}

func NewRewardLedger() *RewardLedger {
	return &RewardLedger{balances: make(map[string]int)}
}

func (l *RewardLedger) Begin(userID string) *RewardTx {
	return &RewardTx{ledger: l, userID: userID}
}

func (tx *RewardTx) Credit(amount int) {
	tx.amount = amount
	tx.ledger.mu.Lock()
	tx.ledger.balances[tx.userID] += amount
	tx.ledger.mu.Unlock()
}

func (tx *RewardTx) Commit()   {}
func (tx *RewardTx) Rollback() { tx.amount = 0 }

func (l *RewardLedger) Balance(userID string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.balances[userID]
}
