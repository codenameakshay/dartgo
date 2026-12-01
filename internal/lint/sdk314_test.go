package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/model"
	"strings"
	"testing"
)

func TestMountedTerminationUsesFlowReachability(t *testing.T) {
	set := features.Latest()
	parsed := astbuilder.ParseFile("void f() { if (true) { return; } }", set, set, features.Version{Major: 3, Minor: 14})
	var block *ast.Block
	ast.Walk(parsed.Unit, func(n ast.Node) bool {
		if b, ok := n.(*ast.Block); ok {
			block = b
		}
		return true
	})
	if block == nil {
		t.Fatal("missing block")
	}
	block.SetMayCompleteNormally(true)
	if terminatesMountFlow(block) {
		t.Fatal("ignored reachable end")
	}
	block.SetMayCompleteNormally(false)
	if !terminatesMountFlow(block) {
		t.Fatal("ignored unreachable end")
	}
	if terminatesMountFlow(nil) {
		t.Fatal("nil terminates")
	}
}

func TestMultilineDocHTML(t *testing.T) {
	source := "/**\n * `<Inline>`\n * <Unknown>\n */\nvoid f() {}"
	set := features.Latest()
	parsed := astbuilder.ParseFile(source, set, set, features.Version{Major: 3, Minor: 14})
	file := &libanalyzer.File{Path: "test.dart", Content: source, Unit: parsed.Unit, Reporter: diagnostic.NewReporter()}
	out, err := libanalyzer.Analyze(&libanalyzer.Library{Files: []*libanalyzer.File{file}, Options: testOptions{rules: []string{"unintended_html_in_doc_comment"}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := out[file]
	if len(got) != 1 || got[0].Code != codeUnintendedHtmlInDocComment || got[0].Offset != 21 || got[0].Length != 9 {
		t.Fatalf("got %+v", got)
	}
}

func TestSDK314RulesRegistered(t *testing.T) {
	for _, name := range []string{"future_sync_value", "unnecessary_this_alias"} {
		if !Ported(name) {
			t.Errorf("%s is not registered", name)
		}
	}
}

func TestThisAliasRequiresPromotionUsage(t *testing.T) {
	for _, tc := range []struct {
		use  string
		want int
	}{
		{"alias.toString();", 0}, {"if (alias is String) {}", 1}, {"(alias) as String;", 1}, {"if (alias == null) {}", 1},
	} {
		t.Run(tc.use, func(t *testing.T) {
			source := "class C { void f() { var alias = this; " + tc.use + " } }"
			version := features.Version{Major: 3, Minor: 14}
			set := features.NewFeatureSet(version, []string{"this-promotion"})
			parsed := astbuilder.ParseFile(source, set, set, version)
			name := "alias"
			fragment := model.NewLocalVariableFragmentImpl(nil, &name)
			element := fragment.Element().(model.LocalVariableElementImpl)
			element.SetType(model.DynamicTypeImpl_instance)
			ast.Walk(parsed.Unit, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.VariableDeclaration:
					if n.Name().Lexeme() == name {
						n.SetDeclaredFragment(fragment)
					}
				case *ast.ThisExpression:
					n.SetStaticType(model.DynamicTypeImpl_instance)
				case *ast.SimpleIdentifier:
					if n.Name() == name {
						n.SetElement(element)
					}
				}
				return true
			})
			file := &libanalyzer.File{Path: "test.dart", Content: source, Unit: parsed.Unit, Reporter: diagnostic.NewReporter()}
			run(&libanalyzer.Library{Files: []*libanalyzer.File{file}, Options: testOptions{rules: []string{"unnecessary_this_alias"}}})
			got := file.Reporter.Diagnostics
			if len(got) != tc.want {
				t.Fatalf("want %d, got %+v", tc.want, got)
			}
			if tc.want == 1 && (got[0].Offset != strings.Index(source, "alias") || got[0].Length != 5) {
				t.Fatalf("wrong alias range: %+v", got)
			}
		})
	}
}
