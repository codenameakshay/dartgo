package formatcli

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/proc"
)

func TestFormatCacheKeyInvalidation(t *testing.T) {
	base := format.Options{
		LanguageVersion: format.Version{Major: 3, Minor: 9},
		PageWidth:       80,
		PageWidthSet:    false,
		TrailingCommas:  format.TrailingCommasAutomate,
		Indent:          0,
	}
	src := []byte("void main() {}\n")
	k0 := formatCacheKeyBytes(formatOptionsHash(base), src)

	// Same options & content -> identical key.
	if k := formatCacheKeyBytes(formatOptionsHash(base), src); k != k0 {
		t.Fatal("same inputs produced different keys")
	}

	// Content change invalidates.
	if k := formatCacheKeyBytes(formatOptionsHash(base), []byte("void main() { }\n")); k == k0 {
		t.Fatal("content change did not invalidate key")
	}

	// Language version change invalidates.
	o := base
	o.LanguageVersion = format.Version{Major: 3, Minor: 6}
	if k := formatCacheKeyBytes(formatOptionsHash(o), src); k == k0 {
		t.Fatal("language version change did not invalidate key")
	}

	// Page width change invalidates.
	o = base
	o.PageWidth = 100
	if k := formatCacheKeyBytes(formatOptionsHash(o), src); k == k0 {
		t.Fatal("page width change did not invalidate key")
	}

	// Configured 0 width vs omitted default 80 invalidates.
	o = base
	o.PageWidth = 0
	o.PageWidthSet = true
	if k := formatCacheKeyBytes(formatOptionsHash(o), src); k == k0 {
		t.Fatal("configured page_width=0 collided with default 80")
	}

	// Trailing commas change invalidates.
	o = base
	o.TrailingCommas = format.TrailingCommasPreserve
	if k := formatCacheKeyBytes(formatOptionsHash(o), src); k == k0 {
		t.Fatal("trailing commas change did not invalidate key")
	}

	// Indent change invalidates.
	o = base
	o.Indent = 2
	if k := formatCacheKeyBytes(formatOptionsHash(o), src); k == k0 {
		t.Fatal("indent change did not invalidate key")
	}

	// Experiment flags change invalidates.
	o = base
	o.ExperimentFlags = []string{"records"}
	if k := formatCacheKeyBytes(formatOptionsHash(o), src); k == k0 {
		t.Fatal("experiment flags change did not invalidate key")
	}

	// Explicit 0.0 language version must NOT collide with latest.
	o = base
	o.LanguageVersion = format.LatestLanguageVersion
	kLatest := formatCacheKeyBytes(formatOptionsHash(o), src)
	o.LanguageVersion = format.Version{Major: 0, Minor: 0}
	if k := formatCacheKeyBytes(formatOptionsHash(o), src); k == kLatest {
		t.Fatal("explicit language version 0.0 collided with latest")
	}
}

func TestFormatCacheTallCleanAndDirtyModes(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	cacheFile := filepath.Join(cacheDir, "dartgo", "format-v1.bin")

	work := t.TempDir()
	cleanPath := filepath.Join(work, "clean.dart")
	dirtyPath := filepath.Join(work, "dirty.dart")
	const cleanSrc = "void ok() {}\n"
	const dirtySrc = "void  bad( ){}\n"
	const dirtyFormatted = "void bad() {}\n"
	write(t, cleanPath, cleanSrc)
	write(t, dirtyPath, dirtySrc)

	// Run 1: populates both clean and dirty entries.
	var out1, err1 bytes.Buffer
	rc := Run([]string{"--output=none", "--set-exit-if-changed", cleanPath, dirtyPath}, os.Stdin, &out1, &err1)
	if rc != 1 || err1.Len() != 0 {
		t.Fatalf("run 1: exit %d, stdout %q, stderr %q", rc, &out1, &err1)
	}
	st1, err := os.Stat(cacheFile)
	if err != nil {
		t.Fatalf("cache file not created: %v", err)
	}

	// Run 2 (warm, --output=none): both hit cache; cache file is not rewritten.
	time.Sleep(15 * time.Millisecond)
	var out2, err2 bytes.Buffer
	rc = Run([]string{"--output=none", "--set-exit-if-changed", cleanPath, dirtyPath}, os.Stdin, &out2, &err2)
	if rc != 1 || err2.Len() != 0 || !strings.Contains(out2.String(), "Changed "+dirtyPath+"\n") || strings.Contains(out2.String(), "clean.dart") {
		t.Fatalf("run 2: exit %d, stdout %q, stderr %q", rc, &out2, &err2)
	}
	st2, err := os.Stat(cacheFile)
	if err != nil {
		t.Fatalf("stat cache file: %v", err)
	}
	if !st2.ModTime().Equal(st1.ModTime()) {
		t.Fatalf("warm cache hit rewrote cache file (mtime %v -> %v)", st1.ModTime(), st2.ModTime())
	}

	// Run 3 (--output=show): clean hits cache and returns full source; dirty misses and formats.
	var out3, err3 bytes.Buffer
	rc = Run([]string{"--output=show", "--summary=none", cleanPath, dirtyPath}, os.Stdin, &out3, &err3)
	if rc != 0 || err3.Len() != 0 || out3.String() != cleanSrc+dirtyFormatted {
		t.Fatalf("run 3 show: exit %d, stdout %q, stderr %q", rc, &out3, &err3)
	}

	// Run 4 (--output=json): clean hits cache and emits exact JSON; dirty misses and formats.
	var out4, err4 bytes.Buffer
	rc = Run([]string{"--output=json", cleanPath, dirtyPath}, os.Stdin, &out4, &err4)
	if rc != 0 || err4.Len() != 0 {
		t.Fatalf("run 4 json: exit %d, stderr %q", rc, &err4)
	}
	wantJSON := fmt.Sprintf(
		"{\"path\":%s,\"source\":%s,\"selection\":{\"offset\":-1,\"length\":-1}}\n{\"path\":%s,\"source\":%s,\"selection\":{\"offset\":-1,\"length\":-1}}\n",
		jsonString(cleanPath), jsonString(cleanSrc), jsonString(dirtyPath), jsonString(dirtyFormatted),
	)
	if out4.String() != wantJSON {
		t.Fatalf("run 4 json:\ngot:  %q\nwant: %q", out4.String(), wantJSON)
	}

	// Run 5 (--output=write): dirty misses and overwrites file on disk; clean untouched.
	var out5, err5 bytes.Buffer
	rc = Run([]string{"--show=all", cleanPath, dirtyPath}, os.Stdin, &out5, &err5)
	if rc != 0 || err5.Len() != 0 {
		t.Fatalf("run 5 write: exit %d, stderr %q", rc, &err5)
	}
	if !strings.HasPrefix(out5.String(), "Unchanged "+cleanPath+"\nFormatted "+dirtyPath+"\n") {
		t.Fatalf("run 5 stdout: %q", out5.String())
	}
	if got, _ := os.ReadFile(dirtyPath); string(got) != dirtyFormatted {
		t.Fatalf("dirty file not formatted: %q", got)
	}
}

func TestFormatCacheDisabledEnv(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	t.Setenv("DARTGO_NO_CACHE", "1")

	work := t.TempDir()
	path := filepath.Join(work, "ok.dart")
	write(t, path, "void ok() {}\n")

	var stdout, stderr bytes.Buffer
	if rc := Run([]string{"--output=none", path}, os.Stdin, &stdout, &stderr); rc != 0 || stderr.Len() != 0 {
		t.Fatalf("exit %d, stderr %q", rc, &stderr)
	}
	cacheFile := filepath.Join(cacheDir, "dartgo", "format-v1.bin")
	if _, err := os.Stat(cacheFile); !os.IsNotExist(err) {
		t.Fatalf("DARTGO_NO_CACHE=1 still created cache file: %v", err)
	}
}

func TestFormatCacheCorruptAndUnwritableRecovery(t *testing.T) {
	work := t.TempDir()
	path := filepath.Join(work, "ok.dart")
	write(t, path, "void ok() {}\n")

	// Build a valid cache file first to derive corrupted variants.
	seedDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", seedDir)
	var out, errBuf bytes.Buffer
	if rc := Run([]string{"--output=none", path}, os.Stdin, &out, &errBuf); rc != 0 {
		t.Fatalf("seed run failed: %d %s", rc, &errBuf)
	}
	validBytes, err := os.ReadFile(filepath.Join(seedDir, "dartgo", "format-v1.bin"))
	if err != nil {
		t.Fatal(err)
	}

	corruptCases := map[string][]byte{
		"empty":     {},
		"truncated": validBytes[:len(validBytes)-1],
		"bad_magic": func() []byte { b := slices.Clone(validBytes); b[0] = 'X'; return b }(),
		"bad_ver": func() []byte {
			b := slices.Clone(validBytes)
			binary.LittleEndian.PutUint32(b[8:12], 999)
			return b
		}(),
		"bad_crc": func() []byte { b := slices.Clone(validBytes); b[len(b)-1] ^= 0xff; return b }(),
	}

	for name, payload := range corruptCases {
		t.Run(name, func(t *testing.T) {
			cdir := t.TempDir()
			t.Setenv("XDG_CACHE_HOME", cdir)
			cf := filepath.Join(cdir, "dartgo", "format-v1.bin")
			if err := os.MkdirAll(filepath.Dir(cf), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(cf, payload, 0o644); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			rc := Run([]string{"--output=none", "--set-exit-if-changed", path}, os.Stdin, &stdout, &stderr)
			if rc != 0 || stderr.Len() != 0 {
				t.Fatalf("corrupt cache %s failed: exit %d, stderr %q", name, rc, &stderr)
			}
			// Cache should have been cleanly rewritten with valid header and CRC.
			repaired, err := os.ReadFile(cf)
			if err != nil {
				t.Fatalf("read repaired cache: %v", err)
			}
			if _, count, ok := parseFormatCacheBytes(repaired); !ok || count != 1 {
				t.Fatalf("repaired cache invalid: ok=%v count=%d", ok, count)
			}
		})
	}

	// Unwritable cache path (a directory sits where the file should be): degrades gracefully.
	t.Run("unwritable_path", func(t *testing.T) {
		cdir := t.TempDir()
		t.Setenv("XDG_CACHE_HOME", cdir)
		cf := filepath.Join(cdir, "dartgo", "format-v1.bin")
		if err := os.MkdirAll(cf, 0o755); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=none", path}, os.Stdin, &stdout, &stderr)
		if rc != 0 || stderr.Len() != 0 {
			t.Fatalf("unwritable cache failed: exit %d, stderr %q", rc, &stderr)
		}
	})
}

func TestFormatCacheConcurrentSaves(t *testing.T) {
	if proc.Windows {
		t.Skip("Windows can skip a save while the file is open, and formats those files again")
	}
	cacheFile := filepath.Join(t.TempDir(), "format-v1.bin")
	const workers = 12
	const perWorker = 40

	optHash := formatOptionsHash(format.Options{LanguageVersion: format.LatestLanguageVersion})
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			c := loadFormatCache(cacheFile)
			for i := range perWorker {
				src := fmt.Sprintf("void f_%d_%d() {}\n", id, i)
				c.put(formatCacheKeyString(optHash, src), cacheStatusClean)
			}
			if err := c.save(); err != nil {
				t.Errorf("worker %d save: %v", id, err)
			}
		}(w)
	}
	wg.Wait()

	final := loadFormatCache(cacheFile)
	wantCount := workers * perWorker
	if final.count != wantCount {
		t.Fatalf("final cache count = %d, want %d (concurrent saves lost updates)", final.count, wantCount)
	}
	for w := range workers {
		for i := range perWorker {
			src := fmt.Sprintf("void f_%d_%d() {}\n", w, i)
			if st := final.get(formatCacheKeyString(optHash, src)); st != cacheStatusClean {
				t.Fatalf("missing key for worker %d item %d: got status %d", w, i, st)
			}
		}
	}
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, count, ok := parseFormatCacheBytes(data); !ok || count != wantCount {
		t.Fatalf("corrupted cache after concurrent saves: ok=%v count=%d", ok, count)
	}
}

func TestFormatCachePrunesStaleTempFiles(t *testing.T) {
	t.Run("default_dir_prunes_stale", func(t *testing.T) {
		dir := t.TempDir()
		cacheFile := filepath.Join(dir, "format-v1.bin")
		stale := filepath.Join(dir, ".format-v1-stale.tmp")
		fresh := filepath.Join(dir, ".format-v1-fresh.tmp")
		write(t, stale, "stale")
		write(t, fresh, "fresh")
		old := time.Now().Add(-10 * time.Minute)
		if err := os.Chtimes(stale, old, old); err != nil {
			t.Fatal(err)
		}

		c := loadFormatCache(cacheFile)
		optHash := formatOptionsHash(format.Options{LanguageVersion: format.LatestLanguageVersion})
		c.put(formatCacheKeyString(optHash, "void ok() {}\n"), cacheStatusClean)
		if err := c.save(); err != nil {
			t.Fatalf("save: %v", err)
		}
		if _, err := os.Stat(stale); !os.IsNotExist(err) {
			t.Fatalf("stale temp file was not pruned: %v", err)
		}
		if _, err := os.Stat(fresh); err != nil {
			t.Fatalf("fresh temp file should be preserved: %v", err)
		}
	})

	t.Run("explicit_override_does_not_prune_parent_dir", func(t *testing.T) {
		dir := t.TempDir()
		cacheFile := filepath.Join(dir, "custom.bin")
		unrelated := filepath.Join(dir, ".format-v1-unrelated.tmp")
		write(t, unrelated, "keep me")
		old := time.Now().Add(-10 * time.Minute)
		if err := os.Chtimes(unrelated, old, old); err != nil {
			t.Fatal(err)
		}

		c := loadFormatCacheWithMode(cacheFile, true)
		if c == nil {
			t.Fatal("expected non-nil cache for non-existent explicit path")
		}
		optHash := formatOptionsHash(format.Options{LanguageVersion: format.LatestLanguageVersion})
		c.put(formatCacheKeyString(optHash, "void ok() {}\n"), cacheStatusClean)
		if err := c.save(); err != nil {
			t.Fatalf("save: %v", err)
		}
		if got, err := os.ReadFile(unrelated); err != nil || string(got) != "keep me" {
			t.Fatalf("explicit override deleted unrelated file in parent dir: err=%v got=%q", err, got)
		}
	})
}

func TestFormatCacheExplicitOverrideProtectsNonCacheFiles(t *testing.T) {
	work := t.TempDir()
	dartFile := filepath.Join(work, "target.dart")
	write(t, dartFile, "void target() {}\n")

	t.Run("empty_dart_file", func(t *testing.T) {
		emptyDart := filepath.Join(work, "empty.dart")
		write(t, emptyDart, "")
		t.Setenv("DARTGO_FORMAT_CACHE", emptyDart)

		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=none", dartFile}, os.Stdin, &stdout, &stderr)
		if rc != 0 || stderr.Len() != 0 {
			t.Fatalf("exit %d, stderr %q", rc, &stderr)
		}
		got, err := os.ReadFile(emptyDart)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("DARTGO_FORMAT_CACHE overwrote empty.dart: got %d bytes", len(got))
		}
		if _, err := os.Stat(emptyDart + ".lock"); !os.IsNotExist(err) {
			t.Fatalf("unexpected lock file created next to empty.dart: %v", err)
		}
	})

	t.Run("raced_create_no_clobber", func(t *testing.T) {
		dir := t.TempDir()
		tmp := filepath.Join(dir, ".format-v1-staged.tmp")
		dst := filepath.Join(dir, "raced.dart")
		payload := []byte("DGFMTC01staged")
		write(t, tmp, string(payload))
		// Simulate another non-locking process creating dst after inspection and before publish.
		const orig = "void raced() {}\n"
		write(t, dst, orig)

		if err := publishFormatCacheFile(tmp, dst, payload, true, false); err != nil {
			t.Fatalf("publishFormatCacheFile returned error: %v", err)
		}
		if got, _ := os.ReadFile(dst); string(got) != orig {
			t.Fatalf("publishFormatCacheFile clobbered raced file: got %q, want %q", got, orig)
		}
		if _, err := os.Stat(tmp); !os.IsNotExist(err) {
			t.Fatalf("staged temp file was not cleaned up: %v", err)
		}
	})

	t.Run("no_hardlink_fs_fallback_creates_and_does_not_clobber", func(t *testing.T) {
		dir := t.TempDir()
		noLink := func(string, string) error { return os.ErrPermission }

		// Build a valid cache payload via a seed cache file.
		seedPath := filepath.Join(dir, "seed.bin")
		seed := loadFormatCache(seedPath)
		optHash := formatOptionsHash(format.Options{LanguageVersion: format.LatestLanguageVersion})
		key := formatCacheKeyString(optHash, "void ok() {}\n")
		seed.put(key, cacheStatusClean)
		if err := seed.save(); err != nil {
			t.Fatalf("seed save: %v", err)
		}
		payload, err := os.ReadFile(seedPath)
		if err != nil {
			t.Fatal(err)
		}

		// 1. Fresh explicit target succeeds via O_CREATE|O_EXCL when os.Link fails.
		tmp1 := filepath.Join(dir, ".format-v1-nolink1.tmp")
		dst1 := filepath.Join(dir, "exfat-cache.bin")
		write(t, tmp1, string(payload))
		if err := publishFormatCacheFileWithLink(tmp1, dst1, payload, true, false, noLink); err != nil {
			t.Fatalf("fallback create failed: %v", err)
		}
		if _, err := os.Stat(tmp1); !os.IsNotExist(err) {
			t.Fatalf("temp file not cleaned up: %v", err)
		}
		loaded := loadFormatCacheWithMode(dst1, true)
		if loaded == nil || loaded.get(key) != cacheStatusClean {
			t.Fatalf("fallback-created cache did not load expected entry: %+v", loaded)
		}

		// 2. Raced existing target is NOT clobbered when os.Link fails.
		tmp2 := filepath.Join(dir, ".format-v1-nolink2.tmp")
		dst2 := filepath.Join(dir, "raced-exfat.dart")
		write(t, tmp2, string(payload))
		const orig = "void keep() {}\n"
		write(t, dst2, orig)
		if err := publishFormatCacheFileWithLink(tmp2, dst2, payload, true, false, noLink); err != nil {
			t.Fatalf("fallback raced create returned error: %v", err)
		}
		if got, _ := os.ReadFile(dst2); string(got) != orig {
			t.Fatalf("fallback clobbered raced file: got %q, want %q", got, orig)
		}
		if _, err := os.Stat(tmp2); !os.IsNotExist(err) {
			t.Fatalf("temp file not cleaned up on raced fallback: %v", err)
		}
	})

	t.Run("non_cache_file", func(t *testing.T) {
		mainDart := filepath.Join(work, "main.dart")
		const orig = "void main() {\n  print('keep me');\n}\n"
		write(t, mainDart, orig)
		t.Setenv("DARTGO_FORMAT_CACHE", mainDart)

		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=none", dartFile}, os.Stdin, &stdout, &stderr)
		if rc != 0 || stderr.Len() != 0 {
			t.Fatalf("exit %d, stderr %q", rc, &stderr)
		}
		got, err := os.ReadFile(mainDart)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != orig {
			t.Fatalf("DARTGO_FORMAT_CACHE overwrote main.dart: got %q, want %q", got, orig)
		}
		if _, err := os.Stat(mainDart + ".lock"); !os.IsNotExist(err) {
			t.Fatalf("unexpected lock file created next to non-cache file: %v", err)
		}
	})

	t.Run("symlink_non_cache", func(t *testing.T) {
		realFile := filepath.Join(work, "real.dart")
		const orig = "void real() {}\n"
		write(t, realFile, orig)
		link := filepath.Join(work, "cache.link")
		if err := os.Symlink(realFile, link); err != nil {
			t.Skipf("symlink unsupported: %v", err)
		}
		t.Setenv("DARTGO_FORMAT_CACHE", link)

		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=none", dartFile}, os.Stdin, &stdout, &stderr)
		if rc != 0 || stderr.Len() != 0 {
			t.Fatalf("exit %d, stderr %q", rc, &stderr)
		}
		if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("symlink was modified: %v", err)
		}
		if got, _ := os.ReadFile(realFile); string(got) != orig {
			t.Fatalf("symlink target was modified: %q", got)
		}
	})

	t.Run("oversized_non_cache", func(t *testing.T) {
		big := filepath.Join(work, "huge.bin")
		f, err := os.Create(big)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString("NOT_A_CACHE_FILE"); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Truncate(maxFormatCacheBytes + 4096); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
		t.Setenv("DARTGO_FORMAT_CACHE", big)

		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=none", dartFile}, os.Stdin, &stdout, &stderr)
		if rc != 0 || stderr.Len() != 0 {
			t.Fatalf("exit %d, stderr %q", rc, &stderr)
		}
		st, err := os.Stat(big)
		if err != nil {
			t.Fatal(err)
		}
		if st.Size() != maxFormatCacheBytes+4096 {
			t.Fatalf("oversized non-cache file was overwritten: size=%d", st.Size())
		}
	})
}

func TestFormatCacheExplicitLanguageVersionZeroDoesNotCollideWithLatest(t *testing.T) {
	realDart := realPinnedDart(t)
	t.Setenv("DARTGO_DART", realDart)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())

	work := t.TempDir()
	path := filepath.Join(work, "rec.dart")
	write(t, path, "var r = (1, 2);\n")

	// Warm the cache under --language-version=latest (records are valid in 3.0+).
	var out1, err1 bytes.Buffer
	if rc := Run([]string{"--output=none", "--language-version=latest", path}, os.Stdin, &out1, &err1); rc != 0 || err1.Len() != 0 {
		t.Fatalf("latest run failed: exit %d, stdout %q, stderr %q", rc, &out1, &err1)
	}

	// Explicit --language-version=0.0 must NOT hit the latest entry; records fail to parse at 0.0.
	var out2, err2 bytes.Buffer
	rc := Run([]string{"--output=none", "--language-version=0.0", path}, os.Stdin, &out2, &err2)
	if rc != 65 {
		t.Fatalf("--language-version=0.0 exit = %d, want 65 (stdout=%q, stderr=%q)", rc, &out2, &err2)
	}
	if !strings.Contains(err2.String(), "records") {
		t.Fatalf("expected records syntax error on stderr, got: %q", err2.String())
	}
}

func TestFormatCacheShortStyle(t *testing.T) {
	withoutDartFormat(t)
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	path := filepath.Join(t.TempDir(), "a.dart")
	const src = "var x = f(a, b,);\n"
	write(t, path, src)

	show := func(version string) string {
		var stdout, stderr bytes.Buffer
		args := []string{"--output=show", "--summary=none", "--show=none", "--language-version=" + version, path}
		if rc := Run(args, os.Stdin, &stdout, &stderr); rc != 0 || stderr.Len() != 0 {
			t.Fatalf("exit %d, stderr %q", rc, &stderr)
		}
		return stdout.String()
	}
	const short, tall = "var x = f(\n  a,\n  b,\n);\n", "var x = f(a, b);\n"
	for range 2 {
		if got := show("3.6"); got != short {
			t.Fatalf("at 3.6: %q, want %q", got, short)
		}
		if got := show("3.7"); got != tall {
			t.Fatalf("at 3.7: %q, want %q", got, tall)
		}
	}

	// Text that one style leaves alone is cached for the language version of that style only.
	write(t, path, short)
	none := func(version string) int {
		var stdout, stderr bytes.Buffer
		return Run([]string{"--output=none", "--set-exit-if-changed", "--language-version=" + version, path}, os.Stdin, &stdout, &stderr)
	}
	for range 2 {
		if a, b := none("3.6"), none("3.7"); a != 0 || b != 1 {
			t.Fatalf("exit %d at 3.6 and %d at 3.7, want 0 and 1", a, b)
		}
	}
	if c := loadFormatCache(filepath.Join(cacheDir, "dartgo", "format-v1.bin")); c.count != 4 {
		t.Fatalf("%d entries in the cache, want 4", c.count)
	}
}

func TestFormatWithDartFreezesZeroPageWidthAgainstLiveConfigEdits(t *testing.T) {
	realDart := realPinnedDart(t)

	work := t.TempDir()
	optsPath := filepath.Join(work, "analysis_options.yaml")
	write(t, optsPath, "formatter:\n  page_width: 0\n")
	shortPath := filepath.Join(work, "short.dart")
	const src = "// @dart=3.6\nvoid f() { call(firstArgument, secondArgument, thirdArgument); }\n"
	options := format.Options{LanguageVersion: format.Version{Major: 3, Minor: 9}, PageWidthSet: true}

	// When dart format runs, mutate the live analysis_options.yaml to page_width: 20.
	// Frozen options must keep page_width: 0 (a split before every argument) rather than
	// wrapping at width 20.
	wrapper := sdkAt(t, filepath.Join(work, "sdk"), DartSDKVersion, fmt.Sprintf(`printf 'formatter:\n  page_width: 20\n' > %q
exec %q "$@"`, optsPath, realDart))
	t.Setenv("DARTGO_DART", wrapper)
	want, err := FormatNative(src, options)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := formatWithDart(src, shortPath, options); err != nil || got != want {
		t.Fatalf("got %q (%v), want %q", got, err, want)
	}

	// Verify syntax errors under staged zero page_width still report the original file path,
	// including when cwd is the temp dir so dart format shortens the staged path.
	t.Setenv("DARTGO_DART", realDart)
	for _, dir := range []string{"", os.TempDir()} {
		if dir != "" {
			t.Chdir(dir)
		}
		_, err = formatWithDart("// @dart=3.6\nvoid bad( {\n", shortPath, options)
		if err == nil || !strings.Contains(err.Error(), prettyName(shortPath)) || strings.Contains(err.Error(), "dartgo-short-opt-") {
			t.Fatalf("cwd %q: syntax error path mismatch: %v", dir, err)
		}
	}
}

func TestFormatCacheNeverCachesSyntaxOrUTF8Errors(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	work := t.TempDir()
	badSyntax := filepath.Join(work, "bad_syntax.dart")
	badUTF8 := filepath.Join(work, "bad_utf8.dart")
	write(t, badSyntax, "void main( {\n")
	write(t, badUTF8, "// \xff\nvoid ok() {}\n")

	for range 2 {
		var out, errBuf bytes.Buffer
		rc := Run([]string{"--output=none", badSyntax, badUTF8}, os.Stdin, &out, &errBuf)
		if rc != 65 || !strings.Contains(errBuf.String(), "Could not format") || !strings.Contains(errBuf.String(), "utf-8") {
			t.Fatalf("exit %d, stderr %q", rc, &errBuf)
		}
	}
	c := loadFormatCache(filepath.Join(cacheDir, "dartgo", "format-v1.bin"))
	if c.count != 0 {
		t.Fatalf("errors were cached: count=%d", c.count)
	}
}

func TestFormatCachePreservesGuardsWhenWarm(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	work := t.TempDir()
	path := filepath.Join(work, "ok.dart")
	write(t, path, "void ok() {}\n")

	// Warm the cache.
	var out, errBuf bytes.Buffer
	if rc := Run([]string{"--output=none", path}, os.Stdin, &out, &errBuf); rc != 0 {
		t.Fatalf("warm failed: %d %s", rc, &errBuf)
	}

	// 1. --summary=profile must still hand off.
	t.Run("summary_profile", func(t *testing.T) {
		t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(t.TempDir(), "sdk"), DartSDKVersion, echoDart))
		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--summary=profile", "--output=none", path}, os.Stdin, &stdout, &stderr)
		if rc != 0 || !strings.HasPrefix(stderr.String(), "dartgo: handing off to dart format: --summary=profile") {
			t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
		}
	})

	// 2. Wrong SDK version must still hand off.
	t.Run("wrong_sdk", func(t *testing.T) {
		t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(t.TempDir(), "sdk"), "3.0.1", echoDart))
		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=none", path}, os.Stdin, &stdout, &stderr)
		if rc != 0 || !strings.Contains(stderr.String(), "Dart SDK 3.0.1 is not 3.11.0 to") {
			t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
		}
	})

	// 3. Invalid analysis_options.yaml must still hand off even for cached file bytes.
	t.Run("invalid_analysis_options", func(t *testing.T) {
		t.Setenv("DARTGO_DART", sdkAt(t, filepath.Join(t.TempDir(), "sdk"), DartSDKVersion, echoDart))
		sub := t.TempDir()
		p := filepath.Join(sub, "ok.dart")
		write(t, p, "void ok() {}\n")
		write(t, filepath.Join(sub, "analysis_options.yaml"), "formatter: [unclosed\n")
		var stdout, stderr bytes.Buffer
		rc := Run([]string{"--output=none", p}, os.Stdin, &stdout, &stderr)
		if rc != 0 || !strings.HasPrefix(stderr.String(), "dartgo: handing off to dart format: invalid YAML") {
			t.Fatalf("exit %d, stdout %q, stderr %q", rc, &stdout, &stderr)
		}
	})
}

func TestCompareUTF16Order(t *testing.T) {
	items := []string{
		"B.dart",
		"a.dart",
		"é.dart",
		"z.dart",
		"sub/x.dart",
		"sub-y/y.dart",
		"sub.dart/q.dart",
		"😀.dart",
		"ｚ.dart",
		"a😀b.dart",
		"aｚb.dart",
	}
	got := slices.Clone(items)
	slices.SortFunc(got, compareUTF16)

	want := slices.Clone(items)
	keys := make(map[string][]uint16, len(want))
	for _, s := range want {
		keys[s] = utf16.Encode([]rune(s))
	}
	slices.SortFunc(want, func(a, b string) int { return slices.Compare(keys[a], keys[b]) })

	if !slices.Equal(got, want) {
		t.Fatalf("compareUTF16 order mismatch:\ngot:  %v\nwant: %v", got, want)
	}
}

func TestFormatCacheBinaryFingerprintInvalidation(t *testing.T) {
	if fp := binaryFingerprint(); fp == "" {
		t.Fatal("binaryFingerprint() returned empty string")
	}
	orig := binaryFPCached
	t.Cleanup(func() { binaryFPCached = orig })

	fo := format.Options{LanguageVersion: format.Version{Major: 3, Minor: 9}, PageWidth: 80}
	binaryFPCached = "v0.4.2|revA|false"
	h1 := formatOptionsHash(fo)
	binaryFPCached = "v0.4.3|revB|false"
	h2 := formatOptionsHash(fo)
	if h1 == h2 {
		t.Fatal("changing binary fingerprint did not invalidate formatOptionsHash")
	}
}

func TestFormatCacheWriteHandoffAliasedArgsNoPoisoning(t *testing.T) {
	realDart := realPinnedDart(t)
	t.Setenv("DARTGO_DART", realDart)

	// 24 bytes unformatted -> 24 bytes formatted ("// @dart=3.6\nint x = 1;\n").
	const unformatted = "// @dart=3.6\nint  x=1; \n"

	for _, show := range []string{"all", "changed"} {
		t.Run("show_"+show, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			work := t.TempDir()
			t.Chdir(work)

			write(t, filepath.Join(work, "a.dart"), unformatted)
			var out1, err1 bytes.Buffer
			rc := Run([]string{"--show=" + show, "./a.dart", "a.dart"}, os.Stdin, &out1, &err1)
			if rc != 0 {
				t.Fatalf("write handoff failed: exit %d, stdout %q, stderr %q", rc, &out1, &err1)
			}

			// Restore unformatted content and verify cache was NOT poisoned as clean.
			write(t, filepath.Join(work, "a.dart"), unformatted)
			var out2, err2 bytes.Buffer
			rc = Run([]string{"--output=none", "--set-exit-if-changed", "a.dart"}, os.Stdin, &out2, &err2)
			if rc != 1 {
				t.Fatalf("cache poisoned on aliased write handoff! exit %d (want 1), stdout %q, stderr %q", rc, &out2, &err2)
			}
		})
	}
}
