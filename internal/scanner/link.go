// Port of util/link.dart, specialised to the scanner's Link<BeginToken>.

package scanner

// Link is an immutable stack; the nil *Link is the empty link.
type Link struct {
	Head *Token
	Tail *Link
}

func (l *Link) IsEmpty() bool { return l == nil }

func (l *Link) IsNotEmpty() bool { return l != nil }

func (l *Link) Prepend(element *Token) *Link { return &Link{Head: element, Tail: l} }

func (l *Link) SlowLength() int {
	n := 0
	for ; l != nil; l = l.Tail {
		n++
	}
	return n
}
