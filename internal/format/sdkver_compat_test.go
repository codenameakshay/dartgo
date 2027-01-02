package format

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func withSDK(t *testing.T, v string) {
	t.Helper()
	orig := sdkver.String()
	t.Cleanup(func() { sdkver.Set(orig) })
	sdkver.Set(v)
}

func TestSDKVerEnumPrimaryConstructor(t *testing.T) {
	const src = "enum const C(int x) { a, b, c }\n"
	const wantOld = "enum const C(int x) {\n  a,\n  b,\n  c\n}\n"
	const wantNew = "enum const C(int x) {\n  a,\n  b,\n  c,\n}\n"

	for _, tc := range []struct {
		sdk  string
		want string
	}{
		{"3.13.1", wantOld},
		{"3.13.2", wantNew},
		{"3.14.4", wantNew},
	} {
		t.Run(tc.sdk, func(t *testing.T) {
			withSDK(t, tc.sdk)
			got, err := Format(src, Options{LanguageVersion: Version{3, 13}})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestSDKVerBlankLineBeforeTrailingComment(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		wantOld string
		wantNew string
	}{
		{
			name:    "compilation_unit",
			src:     "void f() {\n  print(1);\n}\n// trailing\n",
			wantOld: "void f() {\n  print(1);\n}\n\n// trailing\n",
			wantNew: "void f() {\n  print(1);\n}\n// trailing\n",
		},
		{
			name:    "block_body",
			src:     "class C {\n  void m() {\n    print(1);\n  }\n  // trailing\n}\n",
			wantOld: "class C {\n  void m() {\n    print(1);\n  }\n\n  // trailing\n}\n",
			wantNew: "class C {\n  void m() {\n    print(1);\n  }\n  // trailing\n}\n",
		},
		{
			name:    "enum_body",
			src:     "enum E {\n  a;\n  void m() {\n    print(1);\n  }\n  // trailing\n}\n",
			wantOld: "enum E {\n  a;\n\n  void m() {\n    print(1);\n  }\n\n  // trailing\n}\n",
			wantNew: "enum E {\n  a;\n\n  void m() {\n    print(1);\n  }\n  // trailing\n}\n",
		},
		{
			name:    "list_separate_comment",
			src:     "var x = [\n  a,\n  // c\n\n  b,\n];\n",
			wantOld: "var x = [\n  a,\n\n  // c\n  b,\n];\n",
			wantNew: "var x = [\n  a,\n  // c\n\n  b,\n];\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withSDK(t, "3.12.2")
			if got, err := Format(tc.src, Options{LanguageVersion: Version{3, 12}}); err != nil || got != tc.wantOld {
				t.Errorf("3.12.2: err=%v\ngot:\n%s\nwant:\n%s", err, got, tc.wantOld)
			}
			withSDK(t, "3.13.7")
			if got, err := Format(tc.src, Options{LanguageVersion: Version{3, 12}}); err != nil || got != tc.wantNew {
				t.Errorf("3.13.7: err=%v\ngot:\n%s\nwant:\n%s", err, got, tc.wantNew)
			}
		})
	}
}

func TestSDKVer313StyleRulesGating(t *testing.T) {
	style := &FormattingStyle{languageVersion: Version{3, 13}}

	withSDK(t, "3.11.1")
	if style.BlankLineAroundMixinAndExtensionTypes() {
		t.Error("3.11.1: BlankLineAroundMixinAndExtensionTypes should be false")
	}

	withSDK(t, "3.12.2")
	if !style.BlankLineAroundMixinAndExtensionTypes() {
		t.Error("3.12.2: BlankLineAroundMixinAndExtensionTypes should be true at 3.13")
	}
	if style.AvoidSplittingSingleElementCallChainTargets() ||
		style.BlockFormatParameterLists() ||
		style.BlockFormatTypeTest() ||
		!style.BlockFormatIfCaseWithGuard() ||
		style.UseSoftOverflow() ||
		style.SeparateDirectiveSections() ||
		style.PinStateByPageWidthBeforeSolving() ||
		style.AllowTrailingCommaInRepresentationClause() {
		t.Error("3.12.2: 3.13 style rules from dart_style 3.1.10 should be disabled")
	}

	withSDK(t, "3.13.7")
	if !style.AvoidSplittingSingleElementCallChainTargets() ||
		!style.BlockFormatParameterLists() ||
		!style.BlockFormatTypeTest() ||
		style.BlockFormatIfCaseWithGuard() ||
		!style.UseSoftOverflow() ||
		!style.SeparateDirectiveSections() ||
		!style.PinStateByPageWidthBeforeSolving() ||
		!style.AllowTrailingCommaInRepresentationClause() {
		t.Error("3.13.7: 3.13 style rules should be enabled at 3.13")
	}
}

func TestSDKVerExtensionTypeRepresentationClause(t *testing.T) {
	const src = "extension type LongExtensionType(LongTypeName a) implements Something {}\n"
	const wantOld = "extension type LongExtensionType(\n  LongTypeName a\n)\n    implements Something {}\n"
	const wantNew = "extension type LongExtensionType(\n  LongTypeName a\n) implements Something {}\n"

	withSDK(t, "3.11.1")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 10}, PageWidth: 40}); err != nil || got != wantOld {
		t.Errorf("3.11.1: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantOld)
	}
	withSDK(t, "3.12.2")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 10}, PageWidth: 40}); err != nil || got != wantNew {
		t.Errorf("3.12.2: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantNew)
	}
}

func TestSDKVerExtensionTypeRepresentationComments(t *testing.T) {
	const src = "extension type A(/*e*/ @override int a) implements I {}\n"
	const wantOld = "extension type A( /*e*/\n  @override int a\n)\n    implements I {}\n"
	const wantNew = "extension type A(\n  /*e*/ @override int a\n) implements I {}\n"

	withSDK(t, "3.11.1")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 10}, PageWidth: 30}); err != nil || got != wantOld {
		t.Errorf("3.11.1: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantOld)
	}
	withSDK(t, "3.12.2")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 10}, PageWidth: 30}); err != nil || got != wantNew {
		t.Errorf("3.12.2: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantNew)
	}
}

func TestSDKVerShortExtensionTypeNesting(t *testing.T) {
	const src = "extension type const A< // f\nT // g\n> // h\n. // i\nname // j\n( // k\nint // n\na // o\n) // p\n{}\n"
	const wantOld = "extension type const A< // f\n        T // g\n        > // h\n    . // i\n    name // j\n    (\n    // k\n    int // n\n        a // o\n    ) // p\n{}\n"
	const wantNew = "extension type const A< // f\n        T // g\n        > // h\n    . // i\n    name // j\n    (\n        // k\n        int // n\n            a // o\n        ) // p\n{}\n"

	withSDK(t, "3.11.1")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 6}}); err != nil || got != wantOld {
		t.Errorf("3.11.1 short: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantOld)
	}
	withSDK(t, "3.12.2")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 6}}); err != nil || got != wantNew {
		t.Errorf("3.12.2 short: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantNew)
	}
}

func TestSDKVerShortExtensionTypeTrailingComma(t *testing.T) {
	const src = "extension type E(int x,) {}\n"
	const wantOld = "extension type E(int x) {}\n"
	const wantNew = "extension type E(\n  int x,\n) {}\n"

	withSDK(t, "3.11.1")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 6}}); err != nil || got != wantOld {
		t.Errorf("3.11.1 short: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantOld)
	}
	withSDK(t, "3.12.2")
	if got, err := Format(src, Options{LanguageVersion: Version{3, 6}}); err != nil || got != wantNew {
		t.Errorf("3.12.2 short: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantNew)
	}
}

func TestSDKVerEnumMembersPreserveTrailingComma(t *testing.T) {
	const src = "enum E { a, b; int x() => 1; }\n"
	const wantOld = "enum E {\n  a,\n  b\n  ;\n\n  int x() => 1;\n}\n"
	const wantNew = "enum E {\n  a,\n  b;\n\n  int x() => 1;\n}\n"

	opts := Options{LanguageVersion: Version{3, 10}, TrailingCommas: TrailingCommasPreserve}
	withSDK(t, "3.11.1")
	if got, err := Format(src, opts); err != nil || got != wantOld {
		t.Errorf("3.11.1: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantOld)
	}
	withSDK(t, "3.12.2")
	if got, err := Format(src, opts); err != nil || got != wantNew {
		t.Errorf("3.12.2: err=%v\ngot:\n%s\nwant:\n%s", err, got, wantNew)
	}
}

func TestSDKVerListEagerSplit(t *testing.T) {
	// With dart_style 3.1.6's FixedStateForPageWidth (#1809), totalLength counts
	// the block-exempted element's neighbours without resetting after the block
	// element or adding ", ", so a short list splits differently from 3.1.10+.
	// Verify directly on ListPiece.FixedStateForPageWidth.
	before := NewCodePiece(nil, false)
	before.Append("f(", false)
	elem1 := NewListElementPiece(nil, func() Piece { p := NewCodePiece(nil, false); p.Append("aaaa", false); return p }())
	elem2 := NewListElementPiece(nil, func() Piece { p := NewCodePiece(nil, false); p.Append("bbbb", false); return p }())
	after := NewCodePiece(nil, false)
	after.Append(")", false)
	list := NewListPiece(before, []*ListElementPiece{elem1, elem2}, nil, after, NewListStyle(CommasTrailing, 1, false), 1, true)

	// f( + aaaa + bbbb + ) = 11 chars; with ", " it is 13 chars.
	// At pageWidth=12: 3.1.6 does not split (11 < 12), 3.1.10+ splits (13 > 12).
	withSDK(t, "3.12.2")
	if st := list.FixedStateForPageWidth(12); st != nil {
		t.Errorf("3.12.2 at width 12: got %v, want nil", st)
	}
	withSDK(t, "3.13.7")
	if st := list.FixedStateForPageWidth(12); st == nil || *st != StateSplit {
		t.Errorf("3.13.7 at width 12: got %v, want split", st)
	}
	// At pageWidth=11: 3.1.6 splits (>=), 3.1.10+ splits (>).
	withSDK(t, "3.12.2")
	if st := list.FixedStateForPageWidth(11); st == nil || *st != StateSplit {
		t.Errorf("3.12.2 at width 11: got %v, want split", st)
	}
}
