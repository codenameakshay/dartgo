package astbuilder

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// DocCommentBuilder builds the Comment node of a doc comment.
type DocCommentBuilder struct {
	startToken *scanner.Token
}

func NewDocCommentBuilder(p *parser.Parser, r *diagnostic.Reporter, uri string, fs *features.FeatureSet, v features.LibraryLanguageVersion, lineInfo *ast.LineInfo, startToken *scanner.Token) *DocCommentBuilder {
	return &DocCommentBuilder{startToken: startToken}
}

func (b *DocCommentBuilder) Build() *ast.Comment {
	tokens := []*scanner.Token{b.startToken}
	if strings.HasPrefix(b.startToken.Lexeme(), "///") {
		for t := b.startToken.Next; t != nil; t = t.Next {
			if strings.HasPrefix(t.Lexeme(), "///") {
				tokens = append(tokens, t)
			}
		}
	}
	return ast.NewComment(nil, nil, nil, false, nil, tokens)
}
