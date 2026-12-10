package lint

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
)

func TestAvoidJsRoundedIntsMatchesVMClamping(t *testing.T) {
	cases := map[string]int{
		"int a = 0x7fffffffffffffff;":  0,
		"int a = 9223372036854775807;": 0,
		"int a = 0x8000000000000000;":  0,
		"int a = 9007199254740993;":    1,
		"int a = 9007199254740992;":    0,
	}
	for source, want := range cases {
		set := features.Latest()
		parsed := astbuilder.ParseFile(source, set, set, features.Version{Major: 3, Minor: 14})
		file := &libanalyzer.File{Path: "test.dart", Content: source, Unit: parsed.Unit, Reporter: diagnostic.NewReporter()}
		out, err := libanalyzer.Analyze(&libanalyzer.Library{Files: []*libanalyzer.File{file}, Options: testOptions{rules: []string{"avoid_js_rounded_ints"}}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(out[file]); got != want {
			t.Errorf("%s: got %d diagnostics, want %d", source, got, want)
		}
	}
}

func TestDartToIntClampsLikeTheVM(t *testing.T) {
	if got := dartToInt(9223372036854775808.0); got != 9223372036854775807 {
		t.Fatalf("got %d", got)
	}
	if got := dartToInt(-9223372036854775808.0); got != -9223372036854775808 {
		t.Fatalf("got %d", got)
	}
	if got := dartToInt(-2.9); got != -2 {
		t.Fatalf("got %d", got)
	}
}
