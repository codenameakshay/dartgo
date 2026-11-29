package verify

import "testing"

func TestTodoMatcher(t *testing.T) {
	for _, c := range []struct{ comment, kind, text string }{
		{"// TODO: fix", "TODO", "TODO: fix"},
		{"// FIXME(x) later", "FIXME", "FIXME(x) later"},
		{"/* HACK\n *  more\n */", "HACK", "HACK\n *  more"},
		{"// TODOS are not todos", "", ""},
		{"//TODO", "TODO", "TODO"},
	} {
		m := &todoMatcher{s: c.comment, startAt: 1}
		if !m.moveNext() {
			if c.kind != "" {
				t.Errorf("%q: no match", c.comment)
			}
			continue
		}
		if m.kind != c.kind || m.text != c.text {
			t.Errorf("%q: got %q %q, want %q %q", c.comment, m.kind, m.text, c.kind, c.text)
		}
	}
}

func TestCommaSeparated(t *testing.T) {
	for _, c := range []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{"a"}, "'a'"},
		{[]string{"a", "b"}, "'a' and 'b'"},
		{[]string{"a", "b", "c"}, "'a', 'b', and 'c'"},
	} {
		if got := IterableOfStringExtension_quotedAndCommaSeparatedWithAnd(c.in); got != c.want {
			t.Errorf("%v: got %q, want %q", c.in, got, c.want)
		}
	}
}
