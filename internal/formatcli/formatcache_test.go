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
	cacheFile := filepath.Join(t.TempDir(), "format-v1.bin")
	const workers = 12
	const perWorker = 40

	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			c := loadFormatCache(cacheFile)
			optHash := formatOptionsHash(format.Options{})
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
	if final.count == 0 {
		t.Fatal("final cache is empty after concurrent saves")
	}
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, count, ok := parseFormatCacheBytes(data); !ok || count != final.count {
		t.Fatalf("corrupted cache after concurrent saves: ok=%v count=%d", ok, count)
	}
}

func TestFormatCacheShortStyleSkipsDartOnWarmRun(t *testing.T) {
	realDart := realPinnedDart(t)
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	dir := t.TempDir()
	log := filepath.Join(dir, "dart-calls.log")
	wrapper := sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, fmt.Sprintf(`echo "$*" >> %q
exec %q "$@"`, log, realDart))
	t.Setenv("DARTGO_DART", wrapper)

	pkg := filepath.Join(dir, "pkg")
	write(t, filepath.Join(pkg, ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"legacy","rootUri":"../","packageUri":"lib/","languageVersion":"3.1"}]}`)
	f1 := filepath.Join(pkg, "lib", "a.dart")
	f2 := filepath.Join(pkg, "lib", "b.dart")
	f3 := filepath.Join(pkg, "lib", "c.dart")
	write(t, f1, "void a() {\n  print(1);\n}\n")
	write(t, f2, "void b() {\n  print(2);\n}\n")
	write(t, f3, "void c() {\n  print(3);\n}\n")

	// Run 1 (cold): hands off once to real dart format and populates cache.
	var out1, err1 bytes.Buffer
	rc := Run([]string{"--output=none", "--set-exit-if-changed", filepath.Join(pkg, "lib")}, os.Stdin, &out1, &err1)
	if rc != 0 || !strings.Contains(err1.String(), "handing off to dart format:") {
		t.Fatalf("cold short run: exit %d, stdout %q, stderr %q", rc, &out1, &err1)
	}
	b1, _ := os.ReadFile(log)
	if calls := strings.Count(string(b1), "format "); calls != 1 {
		t.Fatalf("cold run dart calls = %d, want 1:\n%s", calls, b1)
	}

	// Run 2 (warm): 100% cache hit -> ZERO dart invocations and empty stderr!
	for _, args := range [][]string{
		{"--output=none", "--set-exit-if-changed", filepath.Join(pkg, "lib")},
		{"--show=all", "--output=none", filepath.Join(pkg, "lib")},
		{"--output=show", "--summary=none", filepath.Join(pkg, "lib")},
		{"--output=json", filepath.Join(pkg, "lib")},
	} {
		var out2, err2 bytes.Buffer
		rc = Run(args, os.Stdin, &out2, &err2)
		if rc != 0 || err2.Len() != 0 {
			t.Fatalf("warm short run %v: exit %d, stdout %q, stderr %q", args, rc, &out2, &err2)
		}
	}
	b2, _ := os.ReadFile(log)
	if calls := strings.Count(string(b2), "format "); calls != 1 {
		t.Fatalf("warm runs spawned dart! total calls = %d, want still 1:\n%s", calls, b2)
	}

	// Run 3 (edit 1 file to be unformatted): only that 1 file runs through dart!
	write(t, f2, "void  b( ){print( 2 );}\n")
	var out3, err3 bytes.Buffer
	rc = Run([]string{"--output=none", "--set-exit-if-changed", filepath.Join(pkg, "lib")}, os.Stdin, &out3, &err3)
	if rc != 1 || err3.Len() != 0 {
		t.Fatalf("edited short run: exit %d, stdout %q, stderr %q", rc, &out3, &err3)
	}
	if !strings.Contains(out3.String(), "Changed "+f2+"\n") || !strings.Contains(out3.String(), "Formatted 3 files (1 changed) in ") {
		t.Fatalf("edited short run stdout: %q", out3.String())
	}
	b3, _ := os.ReadFile(log)
	if calls := strings.Count(string(b3), "format "); calls != 2 {
		t.Fatalf("edited run total dart calls = %d, want 2:\n%s", calls, b3)
	}
	if strings.Contains(string(b3[len(b2):]), f1) || strings.Contains(string(b3[len(b2):]), f3) {
		t.Fatalf("clean cached files were sent to dart:\n%s", b3[len(b2):])
	}

	// Run 4 (warm again with edited file still unformatted, --output=none): dirty hit -> 0 dart spawns!
	var out4, err4 bytes.Buffer
	rc = Run([]string{"--output=none", "--set-exit-if-changed", filepath.Join(pkg, "lib")}, os.Stdin, &out4, &err4)
	if rc != 1 || err4.Len() != 0 || !strings.Contains(out4.String(), "Changed "+f2+"\n") {
		t.Fatalf("warm dirty short run: exit %d, stdout %q, stderr %q", rc, &out4, &err4)
	}
	b4, _ := os.ReadFile(log)
	if calls := strings.Count(string(b4), "format "); calls != 2 {
		t.Fatalf("warm dirty run spawned dart! calls = %d, want 2:\n%s", calls, b4)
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
		if rc != 0 || !strings.Contains(stderr.String(), "Dart SDK 3.0.1 is not the pinned") {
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

func TestFormatCacheShortStyleEmptyFilePartialMiss(t *testing.T) {
	realDart := realPinnedDart(t)
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	dir := t.TempDir()
	log := filepath.Join(dir, "dart-calls.log")
	wrapper := sdkAt(t, filepath.Join(dir, "sdk"), DartSDKVersion, fmt.Sprintf(`echo "$*" >> %q
exec %q "$@"`, log, realDart))
	t.Setenv("DARTGO_DART", wrapper)

	pkg := filepath.Join(dir, "pkg")
	write(t, filepath.Join(pkg, ".dart_tool", "package_config.json"),
		`{"configVersion":2,"packages":[{"name":"legacy","rootUri":"../","packageUri":"lib/","languageVersion":"3.1"}]}`)
	write(t, filepath.Join(pkg, "lib", "a.dart"), "void a() {}\n")
	write(t, filepath.Join(pkg, "lib", "b.dart"), "void b() {}\n")

	// Warm a.dart and b.dart via whole-run handoff.
	var out1, err1 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", filepath.Join(pkg, "lib")}, os.Stdin, &out1, &err1); rc != 0 {
		t.Fatalf("warm seed failed: exit %d, stderr %q", rc, &err1)
	}

	// Add a 0-byte short-style file: triggers single-file partial miss through formatWithDart.
	// In short style (3.1), dart format formats "" -> "\n" (changed, exit 1 with --set-exit-if-changed).
	emptyPath := filepath.Join(pkg, "lib", "empty.dart")
	write(t, emptyPath, "")

	var out2, err2 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", filepath.Join(pkg, "lib")}, os.Stdin, &out2, &err2); rc != 1 || err2.Len() != 0 {
		t.Fatalf("empty short-style partial miss failed: exit %d (want 1), stdout %q, stderr %q", rc, &out2, &err2)
	}
	if !strings.Contains(out2.String(), "Changed "+emptyPath+"\n") || !strings.Contains(out2.String(), "Formatted 3 files (1 changed) in ") {
		t.Fatalf("unexpected stdout: %q", out2.String())
	}

	// Next run should be 100% cache hit (0 new dart spawns) and keep exact exit 1 + stdout.
	bBefore, _ := os.ReadFile(log)
	var out3, err3 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", filepath.Join(pkg, "lib")}, os.Stdin, &out3, &err3); rc != 1 || err3.Len() != 0 {
		t.Fatalf("warm after empty file failed: exit %d (want 1), stdout %q, stderr %q", rc, &out3, &err3)
	}
	bAfter, _ := os.ReadFile(log)
	if len(bAfter) != len(bBefore) {
		t.Fatalf("empty short-style file was not cached; dart spawned again:\n%s", bAfter[len(bBefore):])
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

func TestParseFormatSummaryLine(t *testing.T) {
	for _, tc := range []struct {
		line    string
		files   int
		changed int
		ok      bool
	}{
		{"Formatted 1 file (0 changed) in 0.05 seconds.", 1, 0, true},
		{"Formatted 1 file (1 changed) in 1.23 seconds.", 1, 1, true},
		{"Formatted 269 files (0 changed) in 2.41 seconds.", 269, 0, true},
		{"Formatted 10 files (3 changed) in 0.00 seconds.", 10, 3, true},
		{"Formatted 1 files (0 changed) in 0.05 seconds.", 0, 0, false},
		{"Formatted 2 file (0 changed) in 0.05 seconds.", 0, 0, false},
		{"Formatted 2 files (3 changed) in 0.05 seconds.", 0, 0, false},
		{"Formatted no files in 0.00 seconds.", 0, 0, false},
		{"delegated", 0, 0, false},
		{"", 0, 0, false},
	} {
		f, c, ok := parseFormatSummaryLine(tc.line)
		if ok != tc.ok || f != tc.files || c != tc.changed {
			t.Errorf("parseFormatSummaryLine(%q) = (%d, %d, %v), want (%d, %d, %v)", tc.line, f, c, ok, tc.files, tc.changed, tc.ok)
		}
	}
}
