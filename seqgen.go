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

func (g *Gen) NextN(n int) []int64 {
	if n <= 0 {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]int64, n)
	for i := 0; i < n; i++ {
		out[i] = g.next
		g.next++
	}
	copied := make([]int64, n)
	copy(copied, out)
	return copied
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
