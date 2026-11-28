// LineInfo and CharacterLocation of the analyzer's source/line_info.dart.
package format

import (
	"sort"

	"github.com/codenameakshay/dartgo/internal/ast"
)

// CharacterLocation is a position in the source; both numbers are 1-based.
type CharacterLocation struct {
	LineNumber   int
	ColumnNumber int
}

// LineInfo maps UTF-16 offsets to lines and columns.
type LineInfo struct {
	// LineStarts are the offsets at which each line starts; the first is 0.
	LineStarts []int
}

// NewLineInfo is the line info of a parsed unit.
func NewLineInfo(info *ast.LineInfo) *LineInfo {
	return &LineInfo{LineStarts: info.LineStarts}
}

// GetLocation is LineInfo.getLocation: the line and column of offset.
func (l *LineInfo) GetLocation(offset int) CharacterLocation {
	// The line is the last one that starts at or before the offset.
	line := sort.Search(len(l.LineStarts), func(i int) bool { return l.LineStarts[i] > offset }) - 1
	if line < 0 {
		line = 0
	}
	return CharacterLocation{LineNumber: line + 1, ColumnNumber: offset - l.LineStarts[line] + 1}
}
