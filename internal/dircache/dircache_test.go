package dircache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestRoot(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DC_DIR", dir)
	if got := Root("x", "DC_DIR", "DC_OFF"); got != dir {
		t.Errorf("Root = %q, want the folder from the environment", got)
	}
	t.Setenv("DC_OFF", "1")
	if got := Root("x", "DC_DIR", "DC_OFF"); got != "" {
		t.Errorf("Root = %q while the cache is off", got)
	}
}

func TestLockExcludesAndFollowsTheContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "l")
	unlock, err := Lock(context.Background(), path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := TryLock(path); ok {
		t.Fatal("two holders")
	}
	ctx, cancel := context.WithCancel(context.Background())
	waits := 0
	if _, err := Lock(ctx, path, func() { waits++; cancel() }); !errors.Is(err, context.Canceled) || waits != 1 {
		t.Fatalf("err = %v after %d notices, want canceled after 1", err, waits)
	}
	unlock()
	if unlock, ok := TryLock(path); !ok {
		t.Fatal("the lock stayed after unlock")
	} else {
		unlock()
	}
}

// Writers replace one folder at the same time as readers open it. A reader can find no
// folder for a moment, but never one with files of two writers or without all its files.
func TestReplaceIsNeverSeenHalfDone(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "entry")
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for w := range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 25 {
				_ = Replace(dir, func(stage string) error {
					for _, n := range []string{"a", "b"} {
						if err := os.WriteFile(filepath.Join(stage, n), fmt.Append(nil, w), 0o644); err != nil {
							return err
						}
					}
					return nil
				})
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			// An open folder stays the same one when dir is replaced.
			if d, err := os.Open(dir); err == nil {
				names, _ := d.Readdirnames(-1)
				if len(names) == 1 {
					// The old folder is deleted file by file after it was moved away.
					if now, err := os.ReadDir(dir); err == nil && len(now) == 1 {
						t.Error("half a folder")
					}
				}
				d.Close()
			}
		}
	}()
	wg.Wait()
	close(stop)
	<-done
	a, _ := os.ReadFile(filepath.Join(dir, "a"))
	b, _ := os.ReadFile(filepath.Join(dir, "b"))
	if len(a) == 0 || string(a) != string(b) {
		t.Errorf("a = %q, b = %q", a, b)
	}
	left, _ := os.ReadDir(filepath.Dir(dir))
	if len(left) != 1 {
		t.Errorf("%d folders left, want only the entry", len(left))
	}
}

func TestReplaceKeepsTheOldFolderWhenFillFails(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "entry")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "a"), nil, 0o644)
	if err := Replace(dir, func(string) error { return errors.New("no") }); err == nil {
		t.Fatal("no error")
	}
	if _, err := os.Stat(filepath.Join(dir, "a")); err != nil {
		t.Fatal(err)
	}
}

func TestPruneKeepsUsedEntries(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"old", "used"} {
		dir := filepath.Join(root, n)
		os.Mkdir(dir, 0o755)
		past := time.Now().Add(-2 * maxAge)
		os.Chtimes(dir, past, past)
	}
	Used(filepath.Join(root, "used"))
	Prune(root)
	left, _ := os.ReadDir(root)
	if len(left) != 1 || left[0].Name() != "used" {
		t.Errorf("left: %v", left)
	}
}

func TestPathsMoveBetweenCheckouts(t *testing.T) {
	at := func(root string) Paths {
		return Paths{Workspace: root, Packages: map[string]string{"app": root + "/app", "gen": root + "/app/gen", "io": "/cache/io-1.1.0"}}
	}
	a, b := at("/a"), at("/b")
	for from, want := range map[string]string{
		"/a/app/lib/x.dart":                 "/b/app/lib/x.dart",
		"/a/app/gen/lib/y.dart":             "/b/app/gen/lib/y.dart",
		"/a/.dart_tool/package_config.json": "/b/.dart_tool/package_config.json",
		"/cache/io-1.1.0/lib/io.dart":       "/cache/io-1.1.0/lib/io.dart",
		"/usr/include/stdio.h":              "/usr/include/stdio.h",
	} {
		if got, ok := b.Resolve(a.Portable(from)); !ok || got != want {
			t.Errorf("%s became %q, %v; want %s", from, got, ok, want)
		}
	}
	for _, bad := range []string{"package:gone|lib/x.dart", "package:app|../../secret", "relative"} {
		if got, ok := b.Resolve(bad); ok {
			t.Errorf("Resolve(%q) = %q, want no path", bad, got)
		}
	}
}

func TestPathsSeeThroughSymbolicLinks(t *testing.T) {
	dir := RealPath(t.TempDir())
	if err := os.MkdirAll(filepath.Join(dir, "real", "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "real", "lib", "a.dart"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "link")); err != nil {
		t.Skip(err)
	}
	for _, c := range [][2]string{{"real", "link"}, {"link", "real"}} {
		p := Paths{Packages: map[string]string{"app": filepath.Join(dir, c[0])}}
		if got := p.Portable(filepath.Join(dir, c[1], "lib", "a.dart")); got != "package:app|lib/a.dart" {
			t.Errorf("root by %s, path by %s: %s", c[0], c[1], got)
		}
	}
}

func TestReplaceBringsTheOldContentBack(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "entry")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	// Without its stage, the last rename cannot work.
	if err := Replace(dir, os.RemoveAll); err == nil {
		t.Fatal("no error")
	}
	if _, err := os.Stat(filepath.Join(dir, "a")); err != nil {
		t.Errorf("the old folder is gone: %v", err)
	}
}
