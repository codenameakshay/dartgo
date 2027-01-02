package verify

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
)

// Hand port of doc_comment_verifier.dart (arguments in message order through diagnostic.NewLocatable): internal/ast keeps doc directive types
// without their parameters, which docParameters supplies.

type docParameterFormat struct{ displayString string }

var (
	docFormatAny        = &docParameterFormat{"any"}
	docFormatInteger    = &docParameterFormat{"an integer"}
	docFormatURI        = &docParameterFormat{"a URI"}
	docFormatYoutubeURL = &docParameterFormat{"a YouTube URL, starting with '" + docYoutubeURLPrefix + "'"}
)

const docYoutubeURLPrefix = "https://www.youtube.com/watch?v="

type docParameter struct {
	name   string
	format *docParameterFormat
}

type docDirectiveParameters struct {
	positional, named []docParameter
	restAllowed       bool
}

var docParameters = map[*ast.DocDirectiveType]docDirectiveParameters{
	ast.DocDirectiveTypeAnimation: {
		positional: []docParameter{{"width", docFormatInteger}, {"height", docFormatInteger}, {"url", docFormatURI}},
		named:      []docParameter{{"id", docFormatAny}},
	},
	ast.DocDirectiveTypeCanonicalFor: {positional: []docParameter{{"element", docFormatAny}}},
	ast.DocDirectiveTypeCategory:     {restAllowed: true},
	ast.DocDirectiveTypeMacro:        {positional: []docParameter{{"name", docFormatAny}}},
	ast.DocDirectiveTypeSubCategory:  {restAllowed: true},
	ast.DocDirectiveTypeTemplate:     {positional: []docParameter{{"name", docFormatAny}}},
	ast.DocDirectiveTypeTool:         {positional: []docParameter{{"name", docFormatAny}}, restAllowed: true},
	ast.DocDirectiveTypeExample:      {positional: []docParameter{{"file", docFormatAny}}, restAllowed: true},
	ast.DocDirectiveTypeYoutube: {
		positional: []docParameter{{"width", docFormatInteger}, {"height", docFormatInteger}, {"url", docFormatYoutubeURL}},
	},
}

type DocCommentVerifier = *docCommentVerifier

type docCommentVerifier struct{ reporter DiagnosticReporter }

func NewDocCommentVerifier(diagnosticReporter DiagnosticReporter) DocCommentVerifier {
	return &docCommentVerifier{diagnosticReporter}
}

func (v *docCommentVerifier) DocDirective(d ast.DocDirective) {
	switch d := d.(type) {
	case *ast.SimpleDocDirective:
		v.DocDirectiveTag(d.Tag)
	case *ast.BlockDocDirective:
		v.DocDirectiveTag(d.OpeningTag)
		if d.ClosingTag != nil {
			v.DocDirectiveTag(d.ClosingTag)
		}
	}
}

func (v *docCommentVerifier) DocDirectiveTag(tag *ast.DocDirectiveTag) {
	v.validateArgumentCount(tag)
	v.validateArgumentFormat(tag)
}

func (v *docCommentVerifier) DocImport(docImport *ast.DocImport) {
	imp := docImport.Import
	if k := imp.DeferredKeyword(); k != nil {
		v.reporter.Report(DocImportCannotBeDeferred.At(k))
	}
	if cs := imp.Configurations().Slice(); len(cs) > 0 {
		v.reporter.Report(DocImportCannotHaveConfigurations.AtOffset(cs[len(cs)-1].End()-cs[0].Offset(), cs[0].Offset()))
	}
	if before314() {
		if cs := imp.Combinators().Slice(); len(cs) > 0 {
			v.reporter.Report(diagnostic.DocImportCannotHaveCombinators.AtOffset(cs[len(cs)-1].End()-cs[0].Offset(), cs[0].Offset()))
		}
		if p := imp.Prefix(); p != nil {
			v.reporter.Report(diagnostic.DocImportCannotHavePrefix.AtOffset(p.End()-p.Offset(), p.Offset()))
		}
	}
}

func (v *docCommentVerifier) validateArgumentCount(tag *ast.DocDirectiveTag) {
	params := docParameters[tag.Type]
	required := params.positional
	positionalCount, requiredCount := len(tag.PositionalArguments), len(required)
	name := tag.Type.Name
	at := func(l LocatableDiagnostic) { v.reporter.Report(l.AtOffset(tag.End-tag.Offset, tag.Offset)) }
	if positionalCount < requiredCount {
		switch requiredCount - positionalCount {
		case 1:
			at(diagnostic.NewLocatable(diagnostic.DocDirectiveMissingOneArgument, []any{name, required[requiredCount-1].name}, nil))
		case 2:
			at(diagnostic.NewLocatable(diagnostic.DocDirectiveMissingTwoArguments, []any{name, required[requiredCount-2].name, required[requiredCount-1].name}, nil))
		case 3:
			at(diagnostic.NewLocatable(diagnostic.DocDirectiveMissingThreeArguments, []any{name, required[requiredCount-3].name, required[requiredCount-2].name, required[requiredCount-1].name}, nil))
		}
	}
	if params.restAllowed {
		return
	}
	if positionalCount > requiredCount {
		offset := tag.PositionalArguments[requiredCount].Offset
		length := tag.PositionalArguments[positionalCount-1].End - offset
		v.reporter.Report(diagnostic.NewLocatable(diagnostic.DocDirectiveHasExtraArguments, []any{name, positionalCount, requiredCount}, nil).AtOffset(length, offset))
	}
	for _, a := range tag.NamedArguments {
		known := false
		for _, p := range params.named {
			if a.Name != nil && p.name == *a.Name {
				known = true
			}
		}
		if !known && a.Name != nil {
			v.reporter.Report(diagnostic.NewLocatable(diagnostic.DocDirectiveHasUnexpectedNamedArgument, []any{name, *a.Name}, nil).AtOffset(a.End-a.Offset, a.Offset))
		}
	}
}

func (v *docCommentVerifier) validateArgumentFormat(tag *ast.DocDirectiveTag) {
	required := docParameters[tag.Type].positional
	n := min(len(tag.PositionalArguments), len(required))
	for i := 0; i < n; i++ {
		p, a := required[i], tag.PositionalArguments[i]
		ok := true
		switch p.format {
		case docFormatInteger:
			ok = rtTryParseInt(a.Value) != nil
		case docFormatURI:
			_, err := project.ParseURI(a.Value)
			ok = err == nil
		case docFormatYoutubeURL:
			_, err := project.ParseURI(a.Value)
			ok = err == nil && strings.HasPrefix(a.Value, docYoutubeURLPrefix)
		}
		if !ok {
			v.reporter.Report(diagnostic.NewLocatable(diagnostic.DocDirectiveArgumentWrongFormat, []any{p.name, p.format.displayString}, nil).AtOffset(a.End-a.Offset, a.Offset))
		}
	}
}
