package seqgen_test

import (
	"sync"
	"testing"

	"github.com/Bz-Lxt/seqgen"
)

func TestBatchWindowsStayDisjoint(t *testing.T) {
	g := seqgen.New(1)
	start := make(chan struct{})
	var wg sync.WaitGroup
	var first, second []int64
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		first = g.NextN(100)
	}()
	go func() {
		defer wg.Done()
		<-start
		second = g.NextN(100)
	}()
	close(start)
	wg.Wait()
	if len(first) != 100 || len(second) != 100 {
		t.Fatalf("len first=%d second=%d want 100 100", len(first), len(second))
	}
	seenFirst := make(map[int64]struct{}, len(first))
	for _, v := range first {
		if _, ok := seenFirst[v]; ok {
			t.Fatalf("duplicate in first window %d", v)
		}
		seenFirst[v] = struct{}{}
	}
	seenSecond := make(map[int64]struct{}, len(second))
	for _, v := range second {
		if _, ok := seenSecond[v]; ok {
			t.Fatalf("duplicate in second window %d", v)
		}
		if _, ok := seenFirst[v]; ok {
			t.Fatalf("windows collided on %d", v)
		}
		seenSecond[v] = struct{}{}
	}
	if len(first) == 0 || len(second) == 0 {
		return
	}
	keep := second[0]
	first[0] = first[0] + 1_000_000
	if second[0] != keep {
		t.Fatalf("sibling window changed after edit")
	}
}
