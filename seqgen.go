package seqgen

import (
	"errors"
	"fmt"
	"sync"
)

var (
	ErrRollback   = errors.New("seqgen: rollback not allowed")
	ErrOutOfRange = errors.New("seqgen: value out of range")
)

const maxResetTo int64 = 1_000_000_000_000

type Gen struct {
	mu   sync.Mutex
	next int64
}

func New(start int64) *Gen {
	return &Gen{next: start}
}

func (g *Gen) Next() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	v := g.next
	g.next++
	return v
}

func (g *Gen) Peek() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.next
}

func (g *Gen) Reset(to int64) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if to < g.next {
		return ErrRollback
	}
	if to > maxResetTo {
		return fmt.Errorf("seqgen: reset target too large: %w", ErrOutOfRange)
	}
	g.next = to
	return nil
}
