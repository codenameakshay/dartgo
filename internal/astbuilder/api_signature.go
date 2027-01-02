package astbuilder

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// APISignature hashes what the linker can see of a file: every token ParseLink keeps, with
// its doc comments. The linker reads nothing else of the text, so two versions of a file
// with the same signature (and the same language version and directive targets) link to
// the same elements, apart from offsets and line starts.
//
// The bodies ParseLink skips are left out, which is the point: a body or a plain comment
// can change without any importer noticing. A body in a mixin can reach the elements and is
// hashed. Of a method body with a super reference the linker keeps only whether it calls
// the method it overrides. ok is false for text that
// does not scan or parse.
func APISignature(source string, forOverriding, fs *features.FeatureSet, pkg features.Version) (sum [32]byte, ok bool) {
	var api apiTokens
	res := parseWith(source, forOverriding, fs, pkg, parseOptions{link: true}, &api)
	if res.Unit == nil || res.Threw {
		return sum, false
	}
	api.superBodies(res.Unit)
	return api.sum(), true
}

// apiTokens is the scanned token stream of a file and what the parser did with its bodies.
type apiTokens struct {
	// tokens is the stream as scanned: the parser relinks tokens when it recovers.
	tokens []*scanner.Token
	bodies map[*scanner.Token]apiBody // by first token
}

type apiBody struct {
	end  *scanner.Token
	use  parser.BodyUse
	mark byte // stands for the contents in the hash; zero hashes them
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
func (a *apiTokens) body(begin, end *scanner.Token, use parser.BodyUse) {
	if a.bodies == nil {
		a.bodies = map[*scanner.Token]apiBody{}
	}
	b := apiBody{end: end, use: use}
	if use == parser.BodySkipped {
		b.mark = 's'
	}
	if old, seen := a.bodies[begin]; seen && old.use != use {
		b = apiBody{}
	}
	a.bodies[begin] = b
}

// superBodies replaces each method body kept for its super references by what the linker
// takes from it. A body that did not parse as the whole group stays in the hash.
func (a *apiTokens) superBodies(unit *ast.CompilationUnit) {
	ast.Walk(unit, func(n ast.Node) bool {
		m, ok := n.(*ast.MethodDeclaration)
		if !ok {
			return true
		}
		var begin, end *scanner.Token
		switch body := m.Body().(type) {
		case *ast.BlockFunctionBody:
			begin, end = body.Block().LeftBracket(), body.Block().RightBracket()
		case *ast.ExpressionFunctionBody:
			begin, end = body.FunctionDefinition(), body.Semicolon()
		}
		if b := a.bodies[begin]; begin != nil && b.use == parser.BodySuper && b.end == end {
			b.mark = 'n'
			if ast.InvokesSuperSelf(m) {
				b.mark = 'i'
			}
			a.bodies[begin] = b
		}
		return false
	})
}

func (a *apiTokens) sum() [32]byte {
	buf := make([]byte, 0, 16*len(a.tokens))
	text := func(kind byte, s string) {
		buf = append(buf, kind)
		buf = binary.AppendUvarint(buf, uint64(len(s)))
		buf = append(buf, s...)
	}
	end := -1
	var until apiBody
	for _, t := range a.tokens {
		if until.mark != 0 {
			if t != until.end {
				continue
			}
			text(until.mark, "")
			until, end = apiBody{}, -1
		}
		for c := t.PrecedingComments(); c != nil; c = c.Next {
			text('c', c.Lexeme())
		}
		// The parser reads some operators, such as `> >`, by whether they touch.
		kind := byte('t')
		if t.Offset == end && !t.IsEOF() {
			kind = 'a'
		}
		text(kind, t.Lexeme())
		text('k', t.Type.Name)
		end = t.End()
		until = a.bodies[t]
	}
	return sha256.Sum256(buf)
}
