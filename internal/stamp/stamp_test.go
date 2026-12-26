//go:build linux || darwin

package stamp

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// settle waits until files written before it are no longer too new to be trusted.
func settle() { time.Sleep(3 * time.Duration(racyMargin)) }

func TestLoadOnlyWhileInputsAreUnchanged(t *testing.T) {
	cases := map[string]func(t *testing.T, root string){
		"same size, old mtime restored": func(t *testing.T, root string) {
			p := filepath.Join(root, "a.txt")
			st, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, p, "two")
			if err := os.Chtimes(p, st.ModTime(), st.ModTime()); err != nil {
				t.Fatal(err)
			}
		},
		"replaced by a copy": func(t *testing.T, root string) {
			writeFile(t, filepath.Join(root, "new"), "one")
			if err := os.Rename(filepath.Join(root, "new"), filepath.Join(root, "a.txt")); err != nil {
				t.Fatal(err)
			}
		},
		"removed": func(t *testing.T, root string) { os.Remove(filepath.Join(root, "a.txt")) },
		"absent file created": func(t *testing.T, root string) {
			writeFile(t, filepath.Join(root, "sub", "absent"), "")
		},
		"file added to directory": func(t *testing.T, root string) {
			writeFile(t, filepath.Join(root, "dir", "b"), "")
		},
		"mode changed": func(t *testing.T, root string) { os.Chmod(filepath.Join(root, "a.txt"), 0o600) },
		"link points elsewhere": func(t *testing.T, root string) {
			os.Remove(filepath.Join(root, "link"))
			if err := os.Symlink("dir", filepath.Join(root, "link")); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			root, dir := t.TempDir(), t.TempDir()
			writeFile(t, filepath.Join(root, "a.txt"), "one")
			writeFile(t, filepath.Join(root, "dir", "a"), "")
			os.Mkdir(filepath.Join(root, "sub"), 0o755)
			if err := os.Symlink("a.txt", filepath.Join(root, "link")); err != nil {
				t.Fatal(err)
			}
			settle()
			in := NewSet()
			for _, p := range []string{"a.txt", "dir", "sub/absent", "link"} {
				in.Add(filepath.Join(root, p))
			}
			if !Save(dir, "k", "key", in, []byte("payload")) {
				t.Fatal("not saved")
			}
			for range 2 {
				if got, ok := Load(dir, "k", "key"); !ok || string(got) != "payload" {
					t.Fatalf("Load = %q, %v before the change", got, ok)
				}
			}
			if _, ok := Load(dir, "k", "other"); ok {
				t.Fatal("another key hit")
			}
			change(t, root)
			if _, ok := Load(dir, "k", "key"); ok {
				t.Fatal("hit after the change")
			}
		})
	}
}

func TestSaveRefusesWhatCannotBeTrusted(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	p := filepath.Join(root, "a")
	writeFile(t, p, "1")
	settle()

	fresh := NewSet()
	writeFile(t, filepath.Join(root, "new"), "1")
	fresh.Add(filepath.Join(root, "new"))
	if Save(dir, "k", "key", fresh, nil) {
		t.Error("saved with an input written during the run")
	}
	changed := NewSet()
	changed.Add(p)
	os.Remove(p)
	if Save(dir, "k", "key", changed, nil) {
		t.Error("saved with an input removed during the run")
	}
	rejected := NewSet()
	rejected.Reject()
	if Save(dir, "k", "key", rejected, nil) || Save(dir, "k", "key", nil, nil) {
		t.Error("saved a rejected or nil set")
	}
}

func TestLoadRefusesDamagedAndForeignEntries(t *testing.T) {
	dir := t.TempDir()
	save := func() string {
		if !Save(dir, "k", "key", NewSet(), []byte("payload")) {
			t.Fatal("not saved")
		}
		return entryPath(dir, "k", "key")
	}
	p := save()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	for i := range data {
		bad := []byte(string(data))
		bad[i] ^= 0x10
		if err := os.WriteFile(p, bad, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := Load(dir, "k", "key"); ok {
			t.Fatalf("hit with byte %d changed", i)
		}
	}
	for n := range data {
		os.WriteFile(p, data[:n], 0o600)
		if _, ok := Load(dir, "k", "key"); ok {
			t.Fatalf("hit on the first %d bytes", n)
		}
	}
	save()
	os.Chmod(p, 0o666)
	if _, ok := Load(dir, "k", "key"); ok {
		t.Error("hit on an entry others can write")
	}
	os.Rename(p, p+"x")
	os.Symlink(p+"x", p)
	if _, ok := Load(dir, "k", "key"); ok {
		t.Error("hit through a link")
	}
}

func TestInEnvironMatchesEnviron(t *testing.T) {
	if InEnviron("TERM") {
		t.Error("InEnviron(TERM) = true, but Environ only records TERM=dumb")
	}
	t.Setenv("TERM", "xterm-256color")
	a := Environ()
	t.Setenv("TERM", "vt100")
	if b := Environ(); a != b {
		t.Errorf("Environ changed between TERM=xterm-256color and TERM=vt100")
	}
	t.Setenv("TERM", "dumb")
	if c := Environ(); a == c {
		t.Errorf("Environ did not change for TERM=dumb")
	}

	for _, name := range []string{"LIBCLANG_PATH", "HTTP_PROXY", "http_proxy", "CARGO_TARGET_DIR", "CCACHE_DIR"} {
		if !InEnviron(name) {
			t.Errorf("InEnviron(%q) = false, want true", name)
		}
		before := Environ()
		t.Setenv(name, "changed-value")
		if after := Environ(); before == after {
			t.Errorf("Environ did not change when %s was set", name)
		}
	}
}

func TestDirIsOffForUnknownSettings(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", "/cache")
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "DARTGO_") {
			t.Setenv(name, "")
		}
	}
	if Dir() != "/cache/dartgo/stamp-v1" {
		t.Fatalf("Dir = %q", Dir())
	}
	for name, value := range map[string]string{
		"DARTGO_NO_CACHE": "1", "DARTGO_TIMING": "1", "DARTGO_FORMAT_CACHE": "/x", "DARTGO_SOMETHING_NEW": "1",
	} {
		t.Setenv(name, value)
		if Dir() != "" {
			t.Errorf("on with %s=%s", name, value)
		}
		t.Setenv(name, "")
	}
	t.Setenv("XDG_CACHE_HOME", "relative")
	if Dir() != "" {
		t.Error("on with a relative cache directory")
	}
}

func TestPruneKeepsTheNewest(t *testing.T) {
	dir := t.TempDir()
	for i := range maxEntries + 1 {
		p := filepath.Join(dir, strconv.Itoa(i))
		writeFile(t, p, "")
		at := time.Unix(int64(1000+i), 0)
		os.Chtimes(p, at, at)
	}
	prune(dir)
	entries, _ := os.ReadDir(dir)
	if len(entries) != maxEntries*3/4 {
		t.Fatalf("%d entries left", len(entries))
	}
	if _, err := os.Stat(filepath.Join(dir, strconv.Itoa(maxEntries))); err != nil {
		t.Error("the newest entry was removed")
	}
}

func TestAddLookupRecordsWhatDecidesTheLookup(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may run every file that has an execute bit")
	}
	for name, change := range map[string]func(root string) error{
		// The caller cannot run a/tool, so the lookup goes on to b and c.
		"tool appears earlier on PATH": func(root string) error {
			return os.WriteFile(filepath.Join(root, "b", "tool"), nil, 0o755)
		},
		"link on the way to a hard link": func(root string) error {
			os.Remove(filepath.Join(root, "current"))
			return os.Symlink("sdk2", filepath.Join(root, "current"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, dir := t.TempDir(), t.TempDir()
			writeFile(t, filepath.Join(root, "a", "tool"), "")
			os.Chmod(filepath.Join(root, "a", "tool"), 0o645)
			writeFile(t, filepath.Join(root, "sdk1", "tool"), "")
			os.Chmod(filepath.Join(root, "sdk1", "tool"), 0o755)
			for _, d := range []string{"b", "c", "sdk2"} {
				os.Mkdir(filepath.Join(root, d), 0o755)
			}
			if err := os.Link(filepath.Join(root, "sdk1", "tool"), filepath.Join(root, "sdk2", "tool")); err != nil {
				t.Skip(err)
			}
			os.Symlink("sdk1", filepath.Join(root, "current"))
			os.Symlink("../current/tool", filepath.Join(root, "c", "tool"))
			t.Setenv("PATH", strings.Join([]string{filepath.Join(root, "a"), filepath.Join(root, "b"), filepath.Join(root, "c")}, ":"))
			settle()
			in := NewSet()
			in.AddLookup("tool")
			if !Save(dir, "k", "key", in, nil) {
				t.Fatal("not saved")
			}
			if _, ok := Load(dir, "k", "key"); !ok {
				t.Fatal("no hit before the change")
			}
			if err := change(root); err != nil {
				t.Fatal(err)
			}
			if _, ok := Load(dir, "k", "key"); ok {
				t.Fatal("hit after the change")
			}
		})
	}
}
