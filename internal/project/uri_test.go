package project

import (
	"path/filepath"
	"testing"
)

func TestURIResolve(t *testing.T) {
	for _, tc := range []struct{ base, ref, want string }{
		{"package:imp/bad.dart", "../lib/a.dart", "package:imp/lib/a.dart"},
		{"package:imp/bad.dart", "/abs/path.dart", "package:imp/abs/path.dart"},
		{"package:imp/src/a.dart", "../b.dart", "package:imp/b.dart"},
		{"package:imp/bad.dart", "sub/../a.dart", "package:imp/a.dart"},
		{"package:imp/bad.dart", "a\\b.dart", "package:imp/a/b.dart"},
		{"package:imp/bad.dart", "a b.dart", "package:imp/a%20b.dart"},
		{"package:imp/bad.dart", "", "package:imp/bad.dart"},
		{"dart:core", "bool.dart", "dart:core/bool.dart"},
		{"dart:core/bool.dart", "int.dart", "dart:core/int.dart"},
		{"file:///a/b/c.dart", "../d.dart", "file:///a/d.dart"},
		{"file:///a/b/c.dart", "package:x/y.dart", "package:x/y.dart"},
		{"file:///a/b/c.dart", "d.dart#f", "file:///a/b/d.dart#f"},
		{"https://example.com/a.dart", "//EXAMPLE.ORG:00443/b.dart", "https://example.org/b.dart"},
	} {
		base, err := ParseURI(tc.base)
		if err != nil {
			t.Fatal(err)
		}
		ref, err := ParseURI(tc.ref)
		if err != nil {
			t.Fatal(err)
		}
		if got := base.Resolve(ref).String(); got != tc.want {
			t.Errorf("%s + %q = %s, want %s", tc.base, tc.ref, got, tc.want)
		}
	}
}

func TestURIParse(t *testing.T) {
	for in, want := range map[string]string{
		"HTTP://Example.COM/a%7e%2f": "http://example.com/a~%2F",
		"a/./b/../c":                 "a/c",
		"../x":                       "../x",
		"package:foo/%41.dart":       "package:foo/A.dart",
		"file:x":                     "file:///x",
		"a:b":                        "a:b",
	} {
		u, err := ParseURI(in)
		if err != nil {
			t.Fatal(in, err)
		}
		if u.String() != want {
			t.Errorf("%q parses to %s, want %s", in, u, want)
		}
	}
	if _, err := ParseURI("http://host:port/"); err == nil {
		t.Error("expected an invalid port")
	}
}

func TestPackageFilePathRoundTrip(t *testing.T) {
	paths := map[string]string{"/a b/é.dart": "file:///a%20b/%C3%A9.dart"}
	if filepath.Separator == '\\' {
		paths = map[string]string{
			`C:\a b\é.dart`:         "file:///C:/a%20b/%C3%A9.dart",
			`\\server\share\a.dart`: "file://server/share/a.dart",
		}
	}
	for path, want := range paths {
		u := FileURI(path)
		if u.String() != want || u.FilePath() != path || PathOfURL(FileURL(path)) != path {
			t.Errorf("%s: %s, %s, %s", path, u, u.FilePath(), PathOfURL(FileURL(path)))
		}
	}
}
