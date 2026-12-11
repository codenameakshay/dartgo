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
	queues      []*priorityQueue
	epoch       uint64
	bindVisitor bindVisitor

	stateNodes   []stateNode
	solutions    []Solution
	groupCodes   []GroupCode
	codeItems    []codeItem
	expandPieces []Piece
}

func NewSolutionCache(style *FormattingStyle) *SolutionCache {
	return &SolutionCache{Style: style, cache: map[solutionKey]*Solution{}}
}

func (c *SolutionCache) allocStateNode(piece *PieceBase, state State, parent *stateNode) *stateNode {
	if len(c.stateNodes) == 0 {
		c.stateNodes = make([]stateNode, 128)
	}
	n := &c.stateNodes[0]
	c.stateNodes = c.stateNodes[1:]
	*n = stateNode{piece: piece, state: state, parent: parent}
	return n
}

func (c *SolutionCache) allocSolution() *Solution {
	if len(c.solutions) == 0 {
		c.solutions = make([]Solution, 64)
	}
	s := &c.solutions[0]
	c.solutions = c.solutions[1:]
	return s
}

func (c *SolutionCache) allocGroupCode(indent int) *GroupCode {
	if len(c.groupCodes) == 0 {
		c.groupCodes = make([]GroupCode, 64)
	}
	g := &c.groupCodes[0]
	c.groupCodes = c.groupCodes[1:]
	g.indent = indent
	return g
}

func (c *SolutionCache) allocCodeItems(n int) []codeItem {
	if n > 128 {
		return make([]codeItem, n)
	}
	if len(c.codeItems) < n {
		c.codeItems = make([]codeItem, 256)
	}
	s := c.codeItems[:n:n]
	c.codeItems = c.codeItems[n:]
	return s
}

func (c *SolutionCache) allocExpandPieces(src []Piece) []Piece {
	n := len(src)
	if n > 64 {
		dst := make([]Piece, n)
		copy(dst, src)
		return dst
	}
	if len(c.expandPieces) < n {
		c.expandPieces = make([]Piece, 128)
	}
	dst := c.expandPieces[:n:n]
	c.expandPieces = c.expandPieces[n:]
	copy(dst, src)
	return dst
}

func (c *SolutionCache) acquireQueue() *priorityQueue {
	if n := len(c.queues); n > 0 {
		q := c.queues[n-1]
		c.queues = c.queues[:n-1]
		return q
	}
	return newPriorityQueue()
}

func (c *SolutionCache) releaseQueue(q *priorityQueue) {
	clear(q.queue[:q.length])
	q.length = 0
	c.queues = append(c.queues, q)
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
	q := c.acquireQueue()
	solver := Solver{
		cache:            c,
		pageWidth:        pageWidth,
		leadingIndent:    indent,
		subsequentIndent: subsequentIndent,
		queue:            q,
	}
	s := solver.Format(root, stateIfBound)
	c.releaseQueue(q)
	c.cache[key] = s
	return s
}

// nextEpoch returns a value no line of this cache's writers has used yet.
func (c *SolutionCache) nextEpoch() uint64 {
	c.epoch++
	return c.epoch
}
