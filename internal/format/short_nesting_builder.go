// Port of short/nesting_builder.dart and the Indent constants of constants.dart.
package format

// The number of spaces for various kinds of indentation in the short style.
const (
	shortIndentBlock                  = 2
	shortIndentCascade                = 2
	shortIndentExpression             = 4
	shortIndentConstructorInitializer = 4
)

// NestingBuilder keeps track of block indentation and expression nesting while the
// source code is being visited and the chunks are being built.
type NestingBuilder struct {
	memory *shortMemory

	// stack are the block indentation levels, each the total number of spaces.
	stack []int

	// pendingNesting, when not nil, is the expression nesting after the next token is
	// written.
	pendingNesting *NestingLevel

	// nesting is the current nesting, ignoring any pending nesting.
	nesting *NestingLevel
}

// indentation is the current number of characters of block indentation.
func (b *NestingBuilder) indentation() int {
	if len(b.stack) == 0 {
		return 0
	}
	return b.stack[len(b.stack)-1]
}

// currentNesting is the current nesting, including any pending nesting.
func (b *NestingBuilder) currentNesting() *NestingLevel {
	if b.pendingNesting != nil {
		return b.pendingNesting
	}
	return b.nesting
}

// indent creates a new indentation level spaces deeper than the current one.
func (b *NestingBuilder) indent(spaces int) { b.stack = append(b.stack, b.indentation()+spaces) }

// unindent discards the most recent indentation level.
func (b *NestingBuilder) unindent() { b.stack = b.stack[:len(b.stack)-1] }

// nest begins a new expression nesting level indent deeper than the current one if it
// splits.
func (b *NestingBuilder) nest(indent int) {
	b.pendingNesting = b.memory.nest(b.currentNesting(), indent)
}

// unnest discards the most recent level of expression nesting.
func (b *NestingBuilder) unnest() {
	b.pendingNesting = b.currentNesting().parent
	if b.pendingNesting == nil {
		panic("unnest() without a preceding nest()")
	}
}

// commitNesting applies any pending nesting now that we are ready for it to take effect.
func (b *NestingBuilder) commitNesting() {
	if b.pendingNesting != nil {
		b.nesting, b.pendingNesting = b.pendingNesting, nil
	}
}
