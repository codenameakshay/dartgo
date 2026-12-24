// Memory of the short style formatter. Formatting makes many small objects that all live
// until the end, so they come from larger allocations.
package format

import "bytes"

// shortMemory holds the objects of formatting one source.
type shortMemory struct {
	// text has the text of all chunks.
	text []byte

	chunks      slab[Chunk]
	blocks      slab[BlockChunk]
	rules       slab[Rule]
	ruleLists   slab[ruleLists]
	constraints slab[ruleConstraints]
	chunkLists  slab[*Chunk]
	nesting     slab[NestingLevel]
	spans       slab[Span]
	spanNodes   slab[spanNode]
	columns     slab[int32]

	// rootNesting is the nesting level of code that is not nested. Dart makes a new one
	// every time, but they have no indentation, so nothing can tell them apart.
	rootNesting *NestingLevel

	// builders are the chunk builders of blocks that have ended, for reuse, and
	// lastBuilderID is the id of the last builder that was handed out.
	builders      []*ChunkBuilder
	lastBuilderID int32
}

// slab hands out elements of larger arrays.
type slab[T any] struct {
	free []T
	size int
}

const (
	slabMinSize = 32
	slabMaxSize = 1024
)

// next returns a new zero element.
func (s *slab[T]) next() *T {
	if len(s.free) == 0 {
		s.grow(1)
	}
	e := &s.free[0]
	s.free = s.free[1:]
	return e
}

// take returns a new empty list with room for n elements.
func (s *slab[T]) take(n int) []T {
	if len(s.free) < n {
		s.grow(n)
	}
	list := s.free[:0:n]
	s.free = s.free[n:]
	return list
}

func (s *slab[T]) grow(n int) {
	s.size = min(max(s.size*2, slabMinSize), slabMaxSize)
	s.free = make([]T, max(s.size, n))
}

// nest creates a new deeper level of nesting indented spaces more characters.
func (m *shortMemory) nest(level *NestingLevel, spaces int) *NestingLevel {
	n := m.nesting.next()
	n.parent, n.indent = level, int32(spaces)
	return n
}

// chunkText is the text of c.
func (m *shortMemory) chunkText(c *Chunk) []byte { return m.text[c.textStart:c.textEnd] }

// appendText appends text to the end of the text of c.
func (m *shortMemory) appendText(c *Chunk, text string) {
	if text == "" {
		return
	}
	if end := int32(len(m.text)); c.textEnd != end {
		// Other text came after it, or this is the first text.
		m.text = append(m.text, m.chunkText(c)...)
		c.textStart = end
	}
	m.text = append(m.text, text...)
	c.textEnd = int32(len(m.text))
	c.textLength += int32(Length16(text))
}

func (m *shortMemory) endsWith(c *Chunk, suffix string) bool {
	text := m.chunkText(c)
	return len(text) >= len(suffix) && string(text[len(text)-len(suffix):]) == suffix
}

// endsWithIdentifierChar is whether the last character is an identifier character.
func (m *shortMemory) endsWithIdentifierChar(c *Chunk) bool {
	text := m.chunkText(c)
	if len(text) == 0 {
		return false
	}
	last := text[len(text)-1]
	return last == '_' || bytes.IndexByte(identifierChars, last) >= 0
}

var identifierChars = []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
