package seqgen_test

import (
	"errors"
	"testing"

	"github.com/Bz-Lxt/seqgen"
)

func TestResetBeyondLimitMatchesSentinel(t *testing.T) {
	g := seqgen.New(1)
	if err := g.Reset(1_000_000_000_000); err != nil {
		t.Fatalf("limit value should be accepted: %v", err)
	}
	if g.Peek() != 1_000_000_000_000 {
		t.Fatalf("peek=%d", g.Peek())
	}
	err := g.Reset(1_000_000_000_001)
	if !errors.Is(err, seqgen.ErrOutOfRange) {
		t.Fatalf("want ErrOutOfRange, got %v", err)
	}
	if g.Peek() != 1_000_000_000_000 {
		t.Fatalf("failed reset should keep peek, got %d", g.Peek())
	}
}
