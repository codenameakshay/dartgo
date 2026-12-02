package fixdata

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
)

type wantDiag struct {
	code    string
	offset  int
	length  int
	message string
}

func assertDiags(t *testing.T, content, pkgName string, want []wantDiag) {
	t.Helper()
	got := Validate(content, pkgName)
	if len(got) != len(want) {
		t.Fatalf("got %d diagnostics, want %d:\ngot:  %s\nwant: %+v", len(got), len(want), formatDiags(got), want)
	}
	for i, w := range want {
		g := got[i]
		if g.Code.Name != w.code || g.Offset != w.offset || g.Length != w.length || g.Message != w.message {
			t.Errorf("diag[%d]:\n got:  code=%q offset=%d len=%d msg=%q\n want: code=%q offset=%d len=%d msg=%q",
				i, g.Code.Name, g.Offset, g.Length, g.Message,
				w.code, w.offset, w.length, w.message)
		}
		if g.Code.Type != diag.TypeCompileTimeError || g.Code.Severity() != diag.SeverityError {
			t.Errorf("diag[%d] %s: expected TypeCompileTimeError/SeverityError, got %v/%v",
				i, g.Code.Name, g.Code.Type, g.Code.Severity())
		}
	}
}

func formatDiags(ds []*diag.Diagnostic) string {
	var b strings.Builder
	for _, d := range ds {
		b.WriteString("\n  ")
		b.WriteString(d.Code.Name)
		b.WriteString(" @")
		b.WriteString(itoa(d.Offset))
		b.WriteString(":")
		b.WriteString(itoa(d.Length))
		b.WriteString(" ")
		b.WriteString(d.Message)
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestEmptyAndCommentOnlyDocuments(t *testing.T) {
	for _, src := range []string{"", "   \n", "# just a comment\n", "\ufeff# bom + comment\n", "null\n"} {
		if got := Validate(src, "pkg"); len(got) != 0 {
			t.Errorf("%q: expected 0 diagnostics, got %s", src, formatDiags(got))
		}
	}
}

func TestAll23DiagnosticCodes(t *testing.T) {
	t.Run("yaml_syntax_error", func(t *testing.T) {
		got := Validate("version: [1, 2\n", "pkg")
		if len(got) != 1 || got[0].Code.Name != "yaml_syntax_error" || !strings.HasPrefix(got[0].Message, "Parse error: ") {
			t.Fatalf("got %s", formatDiags(got))
		}
	})

	t.Run("invalid_value_file_non_map_and_node_types", func(t *testing.T) {
		cases := []struct {
			src, typ string
		}{
			{"[1, 2]", "List"},
			{"true", "bool"},
			{"42", "int"},
			{"3.14", "double"},
			{"'hello'", "String"},
		}
		for _, tc := range cases {
			assertDiags(t, tc.src, "pkg", []wantDiag{{
				code:    "invalid_value",
				offset:  0,
				length:  len(tc.src),
				message: "The value of 'file' should be of type 'Map' but is of type '" + tc.typ + "'.",
			}})
		}
		// Null value inside a field reports 'Null'.
		src := "version: null\ntransforms: []\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "invalid_value",
			offset:  9,
			length:  4,
			message: "The value of 'version' should be of type 'int' but is of type 'Null'.",
		}})
	})

	t.Run("unsupported_version", func(t *testing.T) {
		src := "version: 2\ntransforms: []\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "unsupported_version",
			offset:  9,
			length:  1,
			message: "Only version '1' is supported at this time.",
		}})
	})

	t.Run("invalid_key_and_unsupported_key", func(t *testing.T) {
		src := "version: 1\ntransforms: []\n123: foo\nextra: bar\n"
		assertDiags(t, src, "pkg", []wantDiag{
			{
				code:    "invalid_key",
				offset:  26,
				length:  3,
				message: "Keys must be of type 'String' but found the type 'int'.",
			},
			{
				code:    "unsupported_key",
				offset:  35,
				length:  5,
				message: "The key 'extra' isn't supported.",
			},
		})
	})

	t.Run("missing_key", func(t *testing.T) {
		src := "version: 1\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "missing_key",
			offset:  0,
			length:  len(src),
			message: "Missing the required key 'transforms'.",
		}})
	})

	t.Run("missing_one_of_multiple_keys_and_conflicting_key", func(t *testing.T) {
		// Neither element nor library
		src1 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n"
		assertDiags(t, src1, "pkg", []wantDiag{{
			code:    "missing_one_of_multiple_keys",
			offset:  strings.Index(src1, "title"),
			length:  len(src1) - strings.Index(src1, "title"),
			message: "Exactly one of the following keys must be provided: 'element' or 'library'.",
		}})
		// Both element and library
		src2 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element: {}\n    library: 'a.dart'\n"
		assertDiags(t, src2, "pkg", []wantDiag{{
			code:    "conflicting_key",
			offset:  strings.Index(src2, "title"),
			length:  len(src2) - strings.Index(src2, "title"),
			message: "The key 'element' can't be used when 'library' is also used.",
		}})
		// Conflicting element kind keys in YAML order
		src3 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      method: 'm'\n      class: 'C'\n      inClass: 'A'\n    changes: []\n"
		assertDiags(t, src3, "pkg", []wantDiag{{
			code:    "conflicting_key",
			offset:  strings.Index(src3, "class"),
			length:  5,
			message: "The key 'class' can't be used when 'method' is also used.",
		}})
	})

	t.Run("quirk3_missing_changes_or_oneOf_reported_on_root_map", func(t *testing.T) {
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      class: 'C'\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "missing_one_of_multiple_keys",
			offset:  0,
			length:  len(src),
			message: "Exactly one of the following keys must be provided: 'changes' or 'oneOf'.",
		}})
	})

	t.Run("missing_uri", func(t *testing.T) {
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: []\n      class: 'C'\n    changes: []\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "missing_uri",
			offset:  strings.Index(src, "[]"),
			length:  2,
			message: "At least one URI must be provided.",
		}})
	})

	t.Run("unsupported_static", func(t *testing.T) {
		// On a class (not in containerKeyMap)
		src1 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      class: 'C'\n      static: true\n    changes: []\n"
		assertDiags(t, src1, "pkg", []wantDiag{{
			code:    "unsupported_static",
			offset:  strings.Index(src1, "static"),
			length:  6,
			message: "The key 'static' is only supported for elements in a class, enum, extension, or mixin.",
		}})
		// On a top-level getter (no container)
		src2 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      getter: 'g'\n      static: true\n    changes: []\n"
		assertDiags(t, src2, "pkg", []wantDiag{{
			code:    "unsupported_static",
			offset:  strings.Index(src2, "static"),
			length:  6,
			message: "The key 'static' is only supported for elements in a class, enum, extension, or mixin.",
		}})
	})

	t.Run("invalid_value_one_of_quirk4", func(t *testing.T) {
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      class: 'C'\n    changes:\n      - kind: 'bogus'\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "invalid_value_one_of",
			offset:  strings.Index(src, "'bogus'"),
			length:  7,
			message: "The value of 'kind' must be one of the following: ''addParameter', 'addTypeParameter', 'removeParameter', 'rename', 'renameParameter', or 'replacedBy''.",
		}})
	})

	t.Run("invalid_parameter_style", func(t *testing.T) {
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      function: 'f'\n    changes:\n      - kind: 'addParameter'\n        index: 0\n        name: 'p'\n        style: 'bad'\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "invalid_parameter_style",
			offset:  strings.Index(src, "'bad'"),
			length:  5,
			message: "The parameter style must be one of the following: 'optional_named', 'optional_positional', 'required_named', or 'required_positional'.",
		}})
	})

	t.Run("invalid_required_if", func(t *testing.T) {
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      function: 'f'\n    changes:\n      - kind: 'addParameter'\n        index: 0\n        name: 'p'\n        style: 'required_named'\n        argumentValue:\n          expression: '1'\n          requiredIf: \"'a' == 'a'\"\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "invalid_required_if",
			offset:  strings.Index(src, "requiredIf"),
			length:  10,
			message: "The key 'requiredIf' can only be used with optional named parameters.",
		}})
	})

	t.Run("incompatible_element_kind_and_invalid_change_for_kind", func(t *testing.T) {
		// class -> function is incompatible
		src1 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      class: 'C'\n    changes:\n      - kind: 'replacedBy'\n        newElement:\n          uris: ['a.dart']\n          function: 'f'\n"
		assertDiags(t, src1, "pkg", []wantDiag{{
			code:    "incompatible_element_kind",
			offset:  strings.Index(src1, "uris: ['a.dart']\n          function"),
			length:  len("uris: ['a.dart']\n          function: 'f'\n"),
			message: "An element of kind 'class' can't be replaced by an element of kind 'function'.",
		}})
		// extension is not in compatibleReplacementTypes -> invalid_change_for_kind
		src2 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      extension: 'E'\n    changes:\n      - kind: 'replacedBy'\n        newElement:\n          uris: ['a.dart']\n          class: 'C'\n"
		assertDiags(t, src2, "pkg", []wantDiag{{
			code:    "invalid_change_for_kind",
			offset:  strings.Index(src2, "uris: ['a.dart']\n          class"),
			length:  len("uris: ['a.dart']\n          class: 'C'\n"),
			message: "A change of type 'replacedBy' can't be used for an element of kind 'extension'.",
		}})
	})

	t.Run("library_transform_quirk5", func(t *testing.T) {
		// Wrong kind reports literal 'replacedBy', non-Map entry is silently ignored.
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    library: 'a.dart'\n    changes:\n      - kind: 'rename'\n      - 42\n"
		assertDiags(t, src, "pkg", []wantDiag{{
			code:    "invalid_change_for_kind",
			offset:  strings.Index(src, "'rename'"),
			length:  8,
			message: "A change of type 'replacedBy' can't be used for an element of kind 'library'.",
		}})
	})

	t.Run("missing_template_end_and_undefined_variable_with_utf16", func(t *testing.T) {
		// '😀 {% missing %}' -> emoji is 2 UTF-16 code units!
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      function: 'f'\n    changes:\n      - kind: 'addParameter'\n        index: 0\n        name: 'p'\n        style: 'required_positional'\n        argumentValue:\n          expression: '😀 {% missing %} {% unclosed'\n"
		exprStart := strings.Index(src, "'😀")
		// Quoted scalar -> templateOffset = exprStart + 1.
		// Inside expression: '😀' (2) + ' ' (1) + '{%' (2) + ' ' (1) = 6 -> 'missing' at +6 len 7.
		// Then ' ' (1) + '%}' (2) + ' ' (1) = +17 -> '{%' at +17 len 2.
		assertDiags(t, src, "pkg", []wantDiag{
			{
				code:    "undefined_variable",
				offset:  exprStart + 1 + 6,
				length:  7,
				message: "The variable 'missing' isn't defined.",
			},
			{
				code:    "missing_template_end",
				offset:  exprStart + 1 + 17,
				length:  2,
				message: "Missing the end brace for the template.",
			},
		})
	})

	t.Run("code_fragment_errors_and_quirk6", func(t *testing.T) {
		// unknown_accessor: variable still registers in scope (Quirk #6), so expression {% v %} has NO undefined_variable!
		src1 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      function: 'f'\n    changes:\n      - kind: 'addParameter'\n        index: 0\n        name: 'p'\n        style: 'required_positional'\n        argumentValue:\n          expression: '{% v %}'\n          variables:\n            v:\n              kind: 'fragment'\n              value: 'unknown[0]'\n"
		assertDiags(t, src1, "pkg", []wantDiag{{
			code:    "unknown_accessor",
			offset:  strings.Index(src1, "'unknown[0]'") + 1,
			length:  7,
			message: "The accessor 'unknown' is invalid.",
		}})

		// invalid_character (tab is NOT whitespace in CodeFragmentScanner)
		src2 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      function: 'f'\n    changes:\n      - kind: 'addParameter'\n        index: 0\n        name: 'p'\n        style: 'required_positional'\n        argumentValue:\n          expression: '1'\n          variables:\n            v:\n              kind: 'fragment'\n              value: \"arguments[0]\\t\"\n"
		assertDiags(t, src2, "pkg", []wantDiag{{
			code:    "invalid_character",
			offset:  strings.Index(src2, `"arguments[0]\t"`) + 1 + len("arguments[0]"),
			length:  1,
			message: "Invalid character '\t'.",
		}})

		// missing_token, wrong_token, expected_primary, unexpected_transform_set_token
		src3 := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      function: 'f'\n    variables:\n      a:\n        kind: 'fragment'\n        value: 'arguments['\n      b:\n        kind: 'fragment'\n        value: 'typeArguments[foo]'\n    oneOf:\n      - if: '== '\n        changes: []\n      - if: \"'x' 'y'\"\n        changes: []\n"
		assertDiags(t, src3, "pkg", []wantDiag{
			{
				code:    "missing_token",
				offset:  strings.Index(src3, "'arguments['") + 1 + len("arguments"),
				length:  1,
				message: "Expected to find an identifier or an integer.",
			},
			{
				code:    "wrong_token",
				offset:  strings.Index(src3, "'typeArguments[foo]'") + 1 + len("typeArguments["),
				length:  3,
				message: "Expected to find an integer, but found an identifier.",
			},
			{
				code:    "expected_primary",
				offset:  strings.Index(src3, "'== '") + 1,
				length:  2,
				message: "Expected either an identifier or a string literal.",
			},
			{
				code:    "unexpected_transform_set_token",
				offset:  strings.Index(src3, "'== '") + 1,
				length:  2,
				message: "Didn't expect to find '=='.",
			},
			{
				code:    "unexpected_transform_set_token",
				offset:  strings.Index(src3, `"'x' 'y'"`) + 1 + 4,
				length:  3,
				message: "Didn't expect to find a string.",
			},
		})
	})

	t.Run("quirk8_extra_element_keys_ignored", func(t *testing.T) {
		src := "version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      class: 'C'\n      extraKey: 123\n    changes: []\n"
		assertDiags(t, src, "pkg", nil)
	})

	t.Run("quirk9_uncaught_exceptions_return_zero_errors", func(t *testing.T) {
		cases := []struct {
			name, src string
		}{
			{
				"invalid_uri",
				"version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['package://[::1/a.dart']\n      class: 'C'\n    changes:\n      - kind: 'bogus'\n",
			},
			{
				"unterminated_string_in_condition",
				"version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      class: 'C'\n    oneOf:\n      - if: \"'unterminated\"\n        changes: []\n",
			},
			{
				"trailing_ampersand_at_eof",
				"version: 1\ntransforms:\n  - title: 't'\n    date: 2024-01-01\n    element:\n      uris: ['a.dart']\n      class: 'C'\n    oneOf:\n      - if: '&'\n        changes: []\n",
			},
			{
				"invalid_utf8",
				"version: \xff\n",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := Validate(tc.src, "pkg"); len(got) != 0 {
					t.Fatalf("expected 0 diagnostics on uncaught exception, got %s", formatDiags(got))
				}
			})
		}
	})
}

func TestDateTimeValidation(t *testing.T) {
	valid := []string{
		"2020-01-01",
		"20200101",
		"2020-01-01 12:30:45",
		"2020-01-01T12:30:45.123456Z",
		"2020-01-01T12:30:45+05:30",
		"2020-13-45", // Dart DateTime.parse rolls over components
		"+002020-01-01",
		"-002020-01-01",
	}
	for _, d := range valid {
		if !dartDateValid(d) {
			t.Errorf("dartDateValid(%q) = false, want true", d)
		}
	}
	invalid := []string{
		"",
		"2020-1-1",
		"not-a-date",
		"2020/01/01",
		"+999999-01-01", // exceeds ±8.64e15 ms
		"-999999-01-01",
	}
	for _, d := range invalid {
		if dartDateValid(d) {
			t.Errorf("dartDateValid(%q) = true, want false", d)
		}
	}
}

func TestAllFlutterSDKAndGoRouterFixDataZeroFalsePositives(t *testing.T) {
	var files []string
	flutterRoot := "/Users/codenameakshay/fvm/versions/3.50.1"
	if _, err := os.Stat(flutterRoot); err == nil {
		for _, sub := range []string{
			"packages/flutter/lib/fix_data",
			"packages/flutter_test/lib",
			"packages/flutter_driver/lib",
			"packages/flutter_localizations/lib",
			"packages/integration_test/lib",
			"bin/cache/pkg/sky_engine/lib",
			"bin/cache/dart-sdk/lib/_internal",
		} {
			root := filepath.Join(flutterRoot, sub)
			_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				if filepath.Base(p) == "fix_data.yaml" || (strings.Contains(p, string(filepath.Separator)+"fix_data"+string(filepath.Separator)) && strings.HasSuffix(p, ".yaml")) {
					files = append(files, p)
				}
				return nil
			})
		}
	}
	goRouter := "/tmp/dartgo-bench/go_router/packages/go_router/lib/fix_data.yaml"
	if _, err := os.Stat(goRouter); err == nil {
		files = append(files, goRouter)
	}
	if len(files) == 0 {
		t.Skip("Flutter 3.50.1 / go_router fix_data corpus not present")
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if got := Validate(string(data), "flutter"); len(got) != 0 {
			t.Errorf("%s: unexpected diagnostics: %s", f, formatDiags(got))
		}
	}
	t.Logf("verified %d real-world fix_data YAML files with 0 false positives", len(files))
}
