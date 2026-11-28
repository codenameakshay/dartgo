package astbuilder

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

func TestPopListWithCallerStorageDoesNotAllocate(t *testing.T) {
	stack := NewStackImpl()
	first := scanner.NewToken(scanner.TokenTypeOpenParen, 0, nil)
	second := scanner.NewToken(scanner.TokenTypeCloseParen, 1, nil)
	list := make([]*scanner.Token, 2)
	allocs := testing.AllocsPerRun(10, func() {
		stack.Push(first)
		stack.Push(second)
		got := PopNonNullableList[*scanner.Token](stack, 2, list)
		if len(got) != 2 || got[0] != first || got[1] != second || stack.IsNotEmpty() {
			t.Fatal("pop list did not return the original tokens in push order")
		}
	})
	if allocs != 0 {
		t.Fatalf("popping into caller storage allocated %.0f objects, want none", allocs)
	}
}
