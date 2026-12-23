package astbuilder

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// APISignature hashes what the linker can see of a file: every token ParseLink keeps, with
// its doc comments. The linker reads nothing else of the text, so two versions of a file
// with the same signature (and the same language version and directive targets) link to
// the same elements, apart from offsets and line starts.
//
// The bodies ParseLink skips are left out, which is the point: a body or a plain comment
// can change without any importer noticing. A body it parses, in a mixin or with a super
// reference, can reach the elements and is hashed. ok is false when the parser failed.
func APISignature(source string, forOverriding, fs *features.FeatureSet, pkg features.Version) (sum [32]byte, ok bool) {
	var api apiTokens
	res := parseWith(source, forOverriding, fs, pkg, true, &api)
	if res.Unit == nil || res.Threw {
		return sum, false
	}
	return api.sum(), true
}

// apiTokens is the scanned token stream of a file and the bodies the parser skipped.
type apiTokens struct {
	// tokens is the stream as scanned: the parser relinks tokens when it recovers.
	tokens  []*scanner.Token
	skipped map[*scanner.Token]*scanner.Token // first token of a body -> its last
}

func (a *apiTokens) record(first *scanner.Token) {
	for t := first; t != nil; t = t.Next {
		a.tokens = append(a.tokens, t)
		if t.IsEOF() {
			return
		}
	}
}

// body is the parser's OnDeclarationBody. A body it ever parses counts as parsed.
func (a *apiTokens) body(begin, end *scanner.Token) {
	if a.skipped == nil {
		a.skipped = map[*scanner.Token]*scanner.Token{}
	}
	if old, seen := a.skipped[begin]; seen && old == nil {
		return
	}
	a.skipped[begin] = end
}

func (a *apiTokens) sum() [32]byte {
	buf := make([]byte, 0, 16*len(a.tokens))
	text := func(kind byte, s string) {
		buf = append(buf, kind)
		buf = binary.AppendUvarint(buf, uint64(len(s)))
		buf = append(buf, s...)
	}
	end := -1
	var until *scanner.Token
	for _, t := range a.tokens {
		if until != nil {
			if t != until {
				continue
			}
			until, end = nil, -1
			text('s', "") // the parser saw a skipped body, not an empty one
		}
		for c := t.PrecedingComments(); c != nil; c = c.Next {
			text('c', c.Lexeme())
		}
		// The parser reads some operators, such as `> >`, by whether they touch.
		kind := byte('t')
		if t.Offset == end {
			kind = 'a'
		}
		text(kind, t.Lexeme())
		text('k', t.Type.Name)
		end = t.End()
		until = a.skipped[t]
	}
	return sha256.Sum256(buf)
}
