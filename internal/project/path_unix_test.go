//go:build unix

package project

import (
	"net/url"
	"testing"
)

func TestUnixPathHelpersSpecialCases(t *testing.T) {
	// Within: root / and special characters.
	for _, tc := range []struct {
		parent, path string
		want         bool
	}{
		{"/", "/", false},
		{"/", "/a", true},
		{"/", "/a b/%20/é.dart", true},
		{"/a b", "/a b/%20/é.dart", true},
		{"/a b", "/a bc/d.dart", false},
	} {
		if got := Within(tc.parent, tc.path); got != tc.want {
			t.Errorf("Within(%q, %q) = %v, want %v", tc.parent, tc.path, got, tc.want)
		}
	}

	// JoinPath: root /, relative, spaces, %, non-ASCII.
	for _, tc := range []struct {
		base, rel, want string
	}{
		{"/", "a b/%20/é.dart", "/a b/%20/é.dart"},
		{"/a b", "/%20/é.dart", "/%20/é.dart"},
		{"/a b", "../c %/é.dart", "/c %/é.dart"},
	} {
		if got := JoinPath(tc.base, tc.rel); got != tc.want {
			t.Errorf("JoinPath(%q, %q) = %q, want %q", tc.base, tc.rel, got, tc.want)
		}
	}

	// FileURI / FilePath / FileURL / PathOfURL round-trip and identity with &url.URL{Scheme:"file", Path:p}.
	for _, p := range []string{
		"/",
		"/a b/c.dart",
		"/100%/%20/a%2Fb/é.dart",
		"/a?b#c/d.dart",
	} {
		u := FileURI(p)
		if got := u.FilePath(); got != p {
			t.Errorf("FileURI(%q).FilePath() = %q", p, got)
		}
		gotURL := FileURL(p)
		wantURL := &url.URL{Scheme: "file", Path: p}
		if gotURL.String() != wantURL.String() {
			t.Errorf("FileURL(%q).String() = %q, want %q", p, gotURL.String(), wantURL.String())
		}
		if got := PathOfURL(gotURL); got != p {
			t.Errorf("PathOfURL(FileURL(%q)) = %q", p, got)
		}
	}
}
