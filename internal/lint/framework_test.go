package lint

import (
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
)

type testOptions struct {
	libanalyzer.DefaultOptions
	rules []string
}

func TestLintOnRecoveryAndNullShortingCascade(t *testing.T) {
	const source = `augment extension E on int {}
void bad_name(Object? o) { o?..toString(); }`
	set := features.Latest()
	res := astbuilder.ParseFile(source, set, set, features.Version{Major: 3, Minor: 13})
	f := &libanalyzer.File{Path: "test.dart", Content: source, Unit: res.Unit, Reporter: diagnostic.NewReporter()}
	o := testOptions{rules: []string{"non_constant_identifier_names", "avoid_single_cascade_in_expression_statements"}}
	out, err := libanalyzer.Analyze(&libanalyzer.Library{Files: []*libanalyzer.File{f}, Options: o}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := out[f]
	if len(got) != 2 {
		t.Fatalf("want two lints, got %+v", got)
	}
	for _, d := range got {
		switch d.Code {
		case codeNonConstantIdentifierNames:
			if d.Offset != strings.Index(source, "bad_name") {
				t.Fatalf("lint should name bad_name, not a recovery token: %+v", d)
			}
		case codeAvoidSingleCascadeInExpressionStatements:
			if d.Correction != "Try using the operator '.'." {
				t.Fatalf("wrong cascade advice: %+v", d)
			}
		default:
			t.Fatalf("unexpected lint: %+v", d)
		}
	}
}

func (o testOptions) EnabledLints() []string { return o.rules }

func TestLintReportsAndRespectsIgnores(t *testing.T) {
	for _, tc := range []struct {
		name, prefix    string
		enabled, report bool
	}{
		{name: "enabled", enabled: true, report: true},
		{name: "disabled"},
		{name: "line", prefix: "// ignore: avoid_empty_else\n", enabled: true},
		{name: "file", prefix: "// ignore_for_file: type=lint\n", enabled: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const line = "void f(bool b) { if (b) {} else ; }"
			source := tc.prefix + line
			res := astbuilder.ParseFile(source, features.Latest(), features.Latest(), features.Version{Major: 3, Minor: 13})
			f := &libanalyzer.File{Path: "test.dart", Content: source, Unit: res.Unit, Reporter: diagnostic.NewReporter()}
			options := testOptions{}
			if tc.enabled {
				options.rules = []string{"avoid_empty_else"}
			}
			out, err := libanalyzer.Analyze(&libanalyzer.Library{Files: []*libanalyzer.File{f}, Options: options}, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := out[f]
			if !tc.report {
				if len(got) != 0 {
					t.Fatalf("unexpected diagnostics: %+v", got)
				}
			} else if len(got) != 1 || got[0].Code != codeAvoidEmptyElse || got[0].Offset != 32 || got[0].Length != 1 {
				t.Fatalf("want avoid_empty_else at 32:1, got %+v", got)
			}
		})
	}
}

func TestRulePanicFailsOnlyItsLibrary(t *testing.T) {
	const name = "test_panic"
	define(name, func(r *registry) {
		on(r, func(c *context, _ *ast.CompilationUnit) {
			if c.file.Path == "broken.dart" {
				panic("rule failed")
			}
		})
	})
	t.Cleanup(func() { delete(rules, name) })
	const source = "void f(bool b) { if(b) {} else ; }"
	for _, path := range []string{"broken.dart", "good.dart"} {
		set := features.Latest()
		res := astbuilder.ParseFile(source, set, set, features.Version{Major: 3, Minor: 13})
		f := &libanalyzer.File{Path: path, Content: source, Unit: res.Unit, Reporter: diagnostic.NewReporter()}
		lib := &libanalyzer.Library{Files: []*libanalyzer.File{f}, Options: testOptions{rules: []string{name, "avoid_empty_else"}}}
		ds, err := libanalyzer.Analyze(lib, nil)
		if path == "broken.dart" {
			if ds != nil || err == nil || !strings.Contains(err.Error(), "broken.dart: lints: rule failed") {
				t.Fatalf("broken library: %v, %v", ds, err)
			}
		} else if err != nil || len(ds[f]) != 1 || ds[f][0].Code != codeAvoidEmptyElse {
			t.Fatalf("good library: %v, %v", ds, err)
		}
	}
}
