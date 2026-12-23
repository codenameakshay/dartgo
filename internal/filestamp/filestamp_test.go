package filestamp

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/stamp"
)

func TestMemo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("one")
	if _, ok := stamp.Current(path); !ok {
		t.Skip("no trusted stat here")
	}
	var m Memo[string]
	reads := 0
	get := func() string {
		return m.Get(path, func() (string, bool) {
			reads++
			b, err := os.ReadFile(path)
			return string(b), err == nil
		})
	}
	// Right after a write the stamp proves nothing: a second write can share it.
	if get(); reads != 1 {
		t.Fatal("first read")
	}
	if get(); reads != 2 {
		t.Fatal("a file changed just before the read was kept")
	}
	settle := func() { time.Sleep(35 * time.Millisecond) }
	settle()
	get()
	n := reads
	if got := get(); got != "one" || reads != n {
		t.Fatalf("got %q after %d more reads, want the kept value", got, reads-n)
	}
	// Same size and mtime: only ctime tells.
	st, _ := os.Stat(path)
	write("two")
	if err := os.Chtimes(path, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := get(); got != "two" {
		t.Fatalf("got %q for a changed file with its old size and mtime", got)
	}
	// A replaced file.
	settle()
	get()
	other := path + ".new"
	os.WriteFile(other, []byte("six"), 0o644)
	os.Rename(other, path)
	if got := get(); got != "six" {
		t.Fatalf("got %q for a replaced file", got)
	}
	os.Remove(path)
	if got := get(); got != "" {
		t.Fatalf("got %q for a removed file", got)
	}
	var none *Memo[string]
	if got := none.Get("x", func() (string, bool) { return "read", true }); got != "read" {
		t.Fatalf("nil memo: %q", got)
	}
}

func TestTickSeparatesFileTimes(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) time.Time {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return st.ModTime()
	}
	if m := write("whole"); m.Nanosecond() == 0 {
		t.Skip("the file system keeps whole seconds")
	}
	for range 50 {
		before := write("before")
		tick := Tick()
		after := write("after")
		if !before.Before(tick) || after.Before(tick) {
			t.Fatalf("file before the tick %v, tick %v, file after it %v", before, tick, after)
		}
	}
}
