// Port of back_end/solution_cache.dart.
package format

type solutionKey struct {
	root             Piece
	indent           int
	subsequentIndent int
}

type SolutionCache struct {
	Style *FormattingStyle
	cache map[solutionKey]*Solution
}

func NewSolutionCache(style *FormattingStyle) *SolutionCache {
	return &SolutionCache{Style: style, cache: map[solutionKey]*Solution{}}
}

func (c *SolutionCache) Find(root Piece, stateIfBound *State, pageWidth, indent, subsequentIndent int) *Solution {
	key := solutionKey{root, indent, subsequentIndent}
	if s, ok := c.cache[key]; ok {
		return s
	}
	s := NewSolver(c, pageWidth, indent, subsequentIndent).Format(root, stateIfBound)
	c.cache[key] = s
	return s
}
