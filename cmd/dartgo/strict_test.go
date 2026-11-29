package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/link"
	"github.com/codenameakshay/dartgo/internal/project"
)

// TestStrictOptions reads each testdata/strict fixture's analysis_options.yaml
// through the project model and checks what reaches the resolver (strict modes)
// and the diagnostics driver (errors: overrides, exclude).
func TestStrictOptions(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	type want struct {
		casts, inference, rawTypes bool
		errors                     []project.ErrorProc
		excludes                   []string
	}
	for name, w := range map[string]want{
		"strict_casts":           {casts: true},
		"strict_casts_off":       {},
		"strict_inference":       {inference: true},
		"strict_raw_types":       {rawTypes: true},
		"errors_ignore":          {errors: []project.ErrorProc{{Code: "unused_local_variable"}}},
		"errors_error":           {errors: []project.ErrorProc{{Code: "unused_local_variable", Severity: "error"}}},
		"errors_info":            {errors: []project.ErrorProc{{Code: "dead_code", Severity: "info"}, {Code: "unused_local_variable", Severity: "warning"}}},
		"errors_strict_override": {rawTypes: true, errors: []project.ErrorProc{{Code: "strict_raw_type", Severity: "error"}}},
		"exclude":                {excludes: []string{"lib/gen/**"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "strict", name))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(dir); err != nil {
				t.Fatal(err)
			}
			roots := project.Locate(dir)
			if len(roots) == 0 {
				t.Fatal("no context root")
			}
			ctx := libgraph.NewContext(roots[0], sdk, nil)
			o := ctx.OptionsFor(filepath.Join(dir, "lib", "test.dart"))
			r := link.AnalysisOptions(o)
			if r.StrictCasts() != w.casts || r.StrictInference() != w.inference || r.StrictRawTypes() != w.rawTypes {
				t.Errorf("strict modes casts=%v inference=%v raw-types=%v, want %v %v %v", r.StrictCasts(), r.StrictInference(), r.StrictRawTypes(), w.casts, w.inference, w.rawTypes)
			}
			if len(o.ErrorProcessors) != 0 || len(w.errors) != 0 {
				if !reflect.DeepEqual(o.ErrorProcessors, w.errors) {
					t.Errorf("errors %v, want %v", o.ErrorProcessors, w.errors)
				}
			}
			if len(o.Excludes) != 0 || len(w.excludes) != 0 {
				if !reflect.DeepEqual(o.Excludes, w.excludes) {
					t.Errorf("excludes %v, want %v", o.Excludes, w.excludes)
				}
			}
		})
	}
}

// TestStrictFinal compares `dartgo diags final` on each testdata/strict fixture with
// expected_final.txt, recorded from oracle/bin/diags.dart final.
func TestStrictFinal(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dirs, err := filepath.Glob(filepath.Join("..", "..", "testdata", "strict", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatal("no strict fixtures")
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join(dir, "expected_final.txt"))
			if err != nil {
				t.Fatal(err)
			}
			abs, _ := filepath.Abs(dir)
			var got bytes.Buffer
			if err := runDiags(&got, "final", abs, sdk, map[string]string{}, false); err != nil {
				t.Fatal(err)
			}
			if got.String() != string(want) {
				t.Errorf("got\n%s\nwant\n%s", got.String(), want)
			}
		})
	}
}
