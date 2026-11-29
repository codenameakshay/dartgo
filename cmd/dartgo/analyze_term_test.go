package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

// The expected values are worked out by hand from flutter_tools' wrapText.
func TestWrapText(t *testing.T) {
	long30 := "abcdefghijklmnopqrstuvwxyz0123"
	for _, tc := range []struct {
		name, in string
		width    int
		hanging  int
		want     string
	}{
		{"short", "hello", 20, 7, "hello"},
		{"empty", "", 20, 7, ""},
		// The first line breaks at the last space before column 20.
		{"long message", "aaa bbb ccc ddd eee fff ggg hhh", 20, 7, "aaa bbb ccc ddd eee\n       fff ggg hhh"},
		{"long message, no hanging indent", "aaa bbb ccc ddd eee fff ggg hhh", 20, 0, "aaa bbb ccc ddd eee\nfff ggg hhh"},
		// Rest lines wrap at width - 7 = 13.
		{"hanging indent wraps rest", "aaa bbb ccc ddd eee fff ggg hhh iii jjj kkk", 20, 7, "aaa bbb ccc ddd eee\n       fff ggg hhh\n       iii jjj kkk"},
		{"word longer than width", "abcdefghijklmnopqrstuvwxyz", 10, 0, "abcdefghij\nklmnopqrst\nuvwxyz"},
		{"word longer than width, hanging 7", long30, 20, 7, "abcdefghijklmnopqrst\n       uvwxyz0123"},
		{"keeps newlines", "ab\ncd", 20, 0, "ab\ncd"},
		{"keeps leading whitespace", "  ab", 20, 0, "  ab"},
		// Width below 10 acts as 10.
		{"minimum width", "abcdefghijkl", 3, 0, "abcdefghij\nkl"},
		// A 40-unit line whose visible text is short is not wrapped.
		{"ansi codes are not counted", "\x1b[31m" + strings.Repeat("a", 12) + "\x1b[39m", 14, 0, "\x1b[31m" + strings.Repeat("a", 12) + "\x1b[39m"},
		{"ansi codes stay with their text", "\x1b[31maaaa bbbb cccc\x1b[39m", 10, 0, "\x1b[31maaaa bbbb\ncccc\x1b[39m"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := wrapText(tc.in, tc.width, true, tc.hanging); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	if got := wrapText(strings.Repeat("a ", 30), 10, false, 7); got != strings.Repeat("a ", 30) {
		t.Errorf("shouldWrap=false must not wrap: %q", got)
	}
}

func TestAnsiColor(t *testing.T) {
	const r, reset = "\x1b[31m", "\x1b[39m"
	for in, want := range map[string]string{
		"":           "",
		"a":          r + "a" + reset,
		"a\nb":       r + "a" + reset + "\n" + r + "b" + reset,
		"a\n":        r + "a" + reset + "\n" + r + reset + "\n",
		"x\x1b[39my": r + "x" + reset + r + "y" + reset,
	} {
		if got := ansiColor(in, r); got != want {
			t.Errorf("ansiColor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPreferredStyle(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2026, 11, day, hour, 0, 0, 0, time.Local) }
	for _, tc := range []struct {
		name string
		now  time.Time
		want int
	}{
		{"monday", at(23, 9), 0}, {"friday", at(27, 23), 4},
		{"saturday", at(28, 10), 15}, {"sunday", at(29, 0), 5},
	} {
		if got := preferredStyle(tc.now); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestSpinnerFrames(t *testing.T) {
	var b bytes.Buffer
	s := newSpinner(&b, &termInfo{})
	s.tick()
	s.tick()
	s.tick()
	s.clear()
	// ASCII frames -\|/ start at tick 1 and each frame erases the last one.
	if want := "\\" + "\b|" + "\b/" + "\b \b"; b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
	b.Reset()
	s = newSpinner(&b, &termInfo{emoji: true, style: 19 + 1}) // wraps to the second animation
	s.tick()
	s.tick()
	if want := "⣷" + "\b⣯"; b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
}

func TestStartProgressBytes(t *testing.T) {
	const name = "Analyzing x..."
	pad := strings.Repeat(" ", 59-len(name))
	var b bytes.Buffer
	(&termInfo{color: true}).startProgress(&b, name)()
	if want := name + pad + strings.Repeat(" ", 12) + "\\" + "\b \b" + "\n"; b.String() != want {
		t.Errorf("spinner: got %q, want %q", b.String(), want)
	}
	b.Reset()
	(&termInfo{}).startProgress(&b, name)()
	if want := name + pad + "     \n"; b.String() != want {
		t.Errorf("no color: got %q, want %q", b.String(), want)
	}
}

func TestTermMessages(t *testing.T) {
	term := &termInfo{color: true, columns: 100}
	if got, want := term.errorLine("2 issues found. (ran in 0.1s)"), "\x1b[31m2 issues found. (ran in 0.1s)\x1b[39m\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	var plain *termInfo
	if got := plain.errorLine("x"); got != "x\n" {
		t.Errorf("got %q", got)
	}
	if got := plain.status("x"); got != "x\n" {
		t.Errorf("got %q", got)
	}
}

func TestDetectTermIsNilWithoutTerminal(t *testing.T) {
	if detectTerm(&bytes.Buffer{}) != nil {
		t.Error("a buffer is not a terminal")
	}
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if detectTerm(f) != nil {
		t.Error("/dev/null is a character device but not a terminal")
	}
}
