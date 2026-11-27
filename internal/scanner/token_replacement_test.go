package scanner

import "testing"

func TestReplacementTokenRetainsOriginalTokenChain(t *testing.T) {
	previous := NewToken(TokenTypeIdentifier, 0, nil)
	original := NewToken(TokenTypeIdentifier, 1, nil)
	originalNext := NewToken(TokenTypeIdentifier, 2, nil)
	replacementNext := NewToken(TokenTypeSemicolon, 3, nil)
	previous.SetNext(original)
	original.SetNext(originalNext)
	originalNext.SetNext(replacementNext)

	replacement := NewReplacementToken(TokenTypeCloseParen, original)
	previous.SetNext(replacement)
	replacement.SetNext(replacementNext)

	if got := replacement.ReplacedToken(); got != original {
		t.Fatalf("ReplacedToken() = %p, want original token %p", got, original)
	}
	if got := replacement.ReplacedToken().Next; got != originalNext {
		t.Fatalf("original token Next = %p, want its original successor %p", got, originalNext)
	}
	if replacement.Next != replacementNext {
		t.Fatalf("replacement Next = %p, want relinked successor %p", replacement.Next, replacementNext)
	}
}
