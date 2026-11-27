// Port of util/link.dart, reduced to the immutable stack the parser uses.

package parser

// Link is an immutable stack; the nil *Link is the empty link.
type Link[T any] struct {
	Head T
	Tail *Link[T]
}

func (l *Link[T]) IsEmpty() bool { return l == nil }

func (l *Link[T]) IsNotEmpty() bool { return l != nil }

func (l *Link[T]) Prepend(element T) *Link[T] { return &Link[T]{Head: element, Tail: l} }
