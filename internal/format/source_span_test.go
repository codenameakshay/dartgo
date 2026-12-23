package format

import (
	"errors"
	"testing"
)

// The messages are what `dart format --language-version=2.12` prints.
func TestFormatterExceptionMessage(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{
			"multiline",
			"void f() {\n  g(a: 1, () {\n    x();\n  } 3);\n}\n",
			`Could not format because the source could not be parsed:

line 4, column 5 of a.dart: Expected to find ','.
  ╷
4 │   } 3);
  │     ^
  ╵
line 2, column 11 of a.dart: Positional arguments must occur before named arguments.
  ╷
2 │     g(a: 1, () {
  │ ┌───────────^
3 │ │     x();
4 │ │   } 3);
  │ └───^
  ╵
line 4, column 5 of a.dart: Positional arguments must occur before named arguments.
  ╷
4 │   } 3);
  │     ^
  ╵`,
		},
		{
			"tabs and two statements on a line",
			"void f() {\n\tint x = ;\ty();\n}\n",
			`Could not format because the source could not be parsed:

line 2, column 10 of a.dart: Expected an identifier.
  ╷
2 │     int x = ;    y();
  │             ^
  ╵`,
		},
		{
			"windows newlines",
			"class A {\r\n  void f() {\r\n    g(a: 1, () {\r\n\t\tx();\r\n    });\r\n  }\r\n}\r\n",
			`Could not format because the source could not be parsed:

line 3, column 13 of a.dart: Positional arguments must occur before named arguments.
  ╷
3 │       g(a: 1, () {
  │ ┌─────────────^
4 │ │         x();
5 │ │     });
  │ └─────^
  ╵`,
		},
		{
			"past the end of the source",
			"void f() {\n  h(\"😀\", ",
			`Could not format because the source could not be parsed:

line 2, column 9 of a.dart: Expected to find ';'.
  ╷
2 │   h("😀", 
  │         ^
  ╵
line 2, column 11 of a.dart: Expected to find ')'.
  ╷
2 │   h("😀",  
  │           ^
  ╵
line 2, column 11 of a.dart: Expected to find '}'.
  ╷
2 │   h("😀",  
  │           ^
  ╵`,
		},
		{
			"whole lines",
			"void f() {\n  g(\n    a: 1,\n    () {\n      x();\n    }\n  );\n}\n",
			`Could not format because the source could not be parsed:

line 4, column 5 of a.dart: Positional arguments must occur before named arguments.
  ╷
4 │ ┌     () {
5 │ │       x();
6 │ └     }
  ╵`,
		},
		{
			"multiline with tabs",
			"void f() {\n  g(\n    a: 1,\n\t\t() {\n\t\t\tx();\n\t\t}, b: 2);\n}\n",
			`Could not format because the source could not be parsed:

line 4, column 3 of a.dart: Positional arguments must occur before named arguments.
  ╷
4 │ ┌         () {
5 │ │             x();
6 │ │         }, b: 2);
  │ └─────────^
  ╵`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := NewSourceCode(test.source, true)
			source.URI = "a.dart"
			_, err := FormatSourceAnyStyle(source, Options{LanguageVersion: Version{2, 12}})
			var syntax *FormatterException
			if !errors.As(err, &syntax) {
				t.Fatalf("no syntax error: %v", err)
			}
			if got := syntax.Message(); got != test.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, test.want)
			}
		})
	}
}
