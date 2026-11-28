// Port of back_end/solution_cache.dart.
package format

type solutionKey struct {
	root             Piece
	indent           int
	subsequentIndent int
}

type SolutionCache struct {
	Style       *FormattingStyle
	cache       map[solutionKey]*Solution
	writers     []*CodeWriter
	bindVisitor bindVisitor
	nodes       []stateNode
}

func NewSolutionCache(style *FormattingStyle) *SolutionCache {
	return &SolutionCache{Style: style, cache: map[solutionKey]*Solution{}}
}

func (c *SolutionCache) Find(root Piece, parent *Solution, pageWidth, indent, subsequentIndent int) *Solution {
	key := solutionKey{root, indent, subsequentIndent}
	if s, ok := c.cache[key]; ok {
		return s
	}
	var stateIfBound *State
	if st, ok := parent.PieceStateIfBound(root); ok {
		stateIfBound = &st
	}
	s := NewSolver(c, pageWidth, indent, subsequentIndent).Format(root, stateIfBound)
	c.cache[key] = s
	return s
}
