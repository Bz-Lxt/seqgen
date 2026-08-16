package seqgen

import (
	"errors"
	"sync"
	"testing"
)

func TestNextSequenceAndPeek(t *testing.T) {
	g := New(10)
	if g.Peek() != 10 {
		t.Fatalf("peek before next want 10, got %d", g.Peek())
	}
	if v := g.Next(); v != 10 {
		t.Fatalf("first next want 10, got %d", v)
	}
	if v := g.Next(); v != 11 {
		t.Fatalf("second next want 11, got %d", v)
	}
	if v := g.Next(); v != 12 {
		t.Fatalf("third next want 12, got %d", v)
	}
	if g.Peek() != 13 {
		t.Fatalf("peek after 12 want 13, got %d", g.Peek())
	}
}

func TestResetRollbackKeepsState(t *testing.T) {
	g := New(10)
	_ = g.Next()
	_ = g.Next()
	_ = g.Next()
	if err := g.Reset(5); !errors.Is(err, ErrRollback) {
		t.Fatalf("want ErrRollback, got %v", err)
	}
	if g.Peek() != 13 {
		t.Fatalf("peek should stay 13, got %d", g.Peek())
	}
}

func TestResetForward(t *testing.T) {
	g := New(10)
	_ = g.Next()
	if err := g.Reset(20); err != nil {
		t.Fatal(err)
	}
	if g.Peek() != 20 {
		t.Fatalf("peek want 20, got %d", g.Peek())
	}
	if v := g.Next(); v != 20 {
		t.Fatalf("next want 20, got %d", v)
	}
}

func TestResetSameValue(t *testing.T) {
	g := New(3)
	if err := g.Reset(3); err != nil {
		t.Fatal(err)
	}
	if g.Peek() != 3 {
		t.Fatalf("peek want 3, got %d", g.Peek())
	}
}

func TestConcurrentNextUnique(t *testing.T) {
	g := New(1)
	const n = 100
	ch := make(chan int64, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch <- g.Next()
		}()
	}
	wg.Wait()
	close(ch)
	seen := make(map[int64]struct{}, n)
	for v := range ch {
		if _, ok := seen[v]; ok {
			t.Fatalf("duplicate value %d", v)
		}
		seen[v] = struct{}{}
	}
	if len(seen) != n {
		t.Fatalf("want %d unique values, got %d", n, len(seen))
	}
}
