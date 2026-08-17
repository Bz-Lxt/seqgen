package seqgen

import (
	"errors"
	"sync"
)

var ErrRollback = errors.New("seqgen: rollback not allowed")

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
	g.next = to
	return nil
}

func (g *Gen) Skip(n int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	prev := g.next
	if n > 0 {
		g.next += n
	}
	defer func() { g.next = prev }()
}
