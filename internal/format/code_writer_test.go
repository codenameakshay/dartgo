package format

import (
	"math"
	"strconv"
	"testing"
)

func TestExpansionAfter32BitLineEpoch(t *testing.T) {
	cache := NewSolutionCache(&FormattingStyle{languageVersion: LatestLanguageVersion})
	cache.epoch = math.MaxUint32
	w := NewCodeWriter(1, 2, 2, cache, &Solution{isValid: true})
	piece := NewCodePiece(nil, false)
	w.addLinePiece(piece)
	w.addLinePiece(piece)
	if _, got := w.Finish(); len(got) != 1 || got[0] != piece {
		t.Fatalf("overflowing line got %d expansion pieces, want this piece once", len(got))
	}
}

func TestCodeGroupKeepsWideOffsets(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("offset exceeds 32-bit address space")
	}
	wide := int64(math.MaxInt32) + 42
	group := NewGroupCode(0)
	group.Write("text")
	group.Newline(false, int(wide))
	group.SetFormattingEnabled(false, int(wide))
	builder := &stringBuilder{source: &SourceCode{}, lineEnding: "\n", disableStart: -1}
	builder.traverse(group)
	if int64(builder.indent) != wide || int64(builder.disableStart) != wide {
		t.Fatalf("indent %d, source offset %d, want %d", builder.indent, builder.disableStart, wide)
	}
}
