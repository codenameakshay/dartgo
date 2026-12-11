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

	"github.com/codenameakshay/dartgo/internal/format"
)

func TestIsRacyStat(t *testing.T) {
	const base = int64(1_700_000_000_500_000_000) // sub-second ns
	const ms = int64(time.Millisecond)
	for _, tc := range []struct {
		name string
		m, c int64
		ref  int64
		want bool
	}{
		{"equal_mtime", base, base - 100*ms, base, true},
		{"within_margin_mtime", base - 5*ms, base - 100*ms, base, true},
		{"within_margin_ctime", base - 100*ms, base - 5*ms, base, true},
		{"future_mtime", base + 50*ms, base - 100*ms, base, true},
		{"safe_subsecond", base - 30*ms, base - 30*ms, base, false},
		{"whole_second_racy", 1_700_000_000_000_000_000, 1_700_000_000_000_000_000, 1_700_000_000_500_000_000, true},
		{"whole_second_safe", 1_700_000_000_000_000_000, 1_700_000_000_000_000_000, 1_700_000_001_500_000_000, false},
		{"zero_ref", base - 100*ms, base - 100*ms, 0, true},
	} {
		if got := isRacyStat(tc.m, tc.c, tc.ref); got != tc.want {
			t.Errorf("%s: isRacyStat(%d, %d, %d) = %v, want %v", tc.name, tc.m, tc.c, tc.ref, got, tc.want)
		}
	}
}

func TestFormatStatIndexRacyGitGuardAndCtimeInvalidation(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	statFile := filepath.Join(cacheDir, "dartgo", "format-stat-v1.bin")

	work := t.TempDir()
	path := filepath.Join(work, "a.dart")
	const clean = "void ok() {}\n" // 13 bytes
	const dirty = "void  ok(){}\n" // 13 bytes (exact same length!)
	write(t, path, clean)

	// 1. Direct put() immediately after write (<20ms) must reject racy entry at read time,
	// even if save() runs much later (preventing delayed promotion of a racy read).
	stNow, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	optHash := formatOptionsHash(format.Options{LanguageVersion: format.LatestLanguageVersion})
	directIdx := loadStatIndex(statFile, statIndexEnvHash())
	directIdx.put(stNow, optHash, cacheStatusClean, time.Now().UnixNano())
	time.Sleep(35 * time.Millisecond)
	if err := directIdx.save(); err != nil {
		t.Fatalf("direct save: %v", err)
	}
	if _, err := os.Stat(statFile); !os.IsNotExist(err) {
		t.Fatalf("racy file read immediately after write should not have been persisted even after delayed save")
	}

	// 2. End-to-end Run() on a file with future/racy mtime must not persist it into stat index.
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	var out1, err1 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", path}, os.Stdin, &out1, &err1); rc != 0 || err1.Len() != 0 {
		t.Fatalf("racy run failed: exit %d, stderr %q", rc, &err1)
	}
	if _, err := os.Stat(statFile); !os.IsNotExist(err) {
		t.Fatalf("racy/future-mtime file should not have been persisted into stat index")
	}

	// 3. Reset mtime to 1s in the past and wait past the racy ctime margin so the file is non-racy.
	past := time.Now().Add(-time.Second)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}
	time.Sleep(35 * time.Millisecond)
	var out2, err2 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", path}, os.Stdin, &out2, &err2); rc != 0 || err2.Len() != 0 {
		t.Fatalf("non-racy run failed: exit %d, stderr %q", rc, &err2)
	}
	stIdx1, err := os.Stat(statFile)
	if err != nil {
		t.Fatalf("stat index not created after non-racy run: %v", err)
	}
	loaded := loadStatIndex(statFile, statIndexEnvHash())
	if loaded.count != 1 {
		t.Fatalf("stat index count = %d, want 1", loaded.count)
	}

	// 3. Warm stat hit must NOT rewrite format-stat-v1.bin.
	time.Sleep(15 * time.Millisecond)
	var out3, err3 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", path}, os.Stdin, &out3, &err3); rc != 0 || err3.Len() != 0 {
		t.Fatalf("warm stat hit failed: exit %d, stderr %q", rc, &err3)
	}
	stIdx2, err := os.Stat(statFile)
	if err != nil {
		t.Fatal(err)
	}
	if !stIdx2.ModTime().Equal(stIdx1.ModTime()) {
		t.Fatalf("warm stat hit rewrote stat index (%v -> %v)", stIdx1.ModTime(), stIdx2.ModTime())
	}

	// 4. Same-length edit + restored mtime (touch -r / cp -p): ctime changes -> MUST detect dirty!
	origSt, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, dirty)
	if err := os.Chtimes(path, origSt.ModTime(), origSt.ModTime()); err != nil {
		t.Fatal(err)
	}
	var out4, err4 bytes.Buffer
	rc := Run([]string{"--output=none", "--set-exit-if-changed", path}, os.Stdin, &out4, &err4)
	if rc != 1 || !strings.Contains(out4.String(), "Changed "+path+"\n") {
		t.Fatalf("same-size restored-mtime edit missed! exit %d (want 1), stdout %q, stderr %q", rc, &out4, &err4)
	}
}

func TestFormatStatIndexCatchesChmodUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores chmod 000")
	}
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)

	work := t.TempDir()
	path := filepath.Join(work, "a.dart")
	write(t, path, "void ok() {}\n")
	time.Sleep(35 * time.Millisecond)

	// Populate stat index.
	var out1, err1 bytes.Buffer
	if rc := Run([]string{"--output=none", path}, os.Stdin, &out1, &err1); rc != 0 {
		t.Fatalf("seed failed: %d %s", rc, &err1)
	}

	// Make unreadable: mode & ctime change -> must NOT hit stat index!
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

	var out2, err2 bytes.Buffer
	rc := Run([]string{"--output=none", path}, os.Stdin, &out2, &err2)
	if rc != 65 || !strings.Contains(err2.String(), "permission denied") {
		t.Fatalf("chmod 000 was masked by stat index! exit %d, stdout %q, stderr %q", rc, &out2, &err2)
	}
}

func TestFormatStatIndexOptionsEnvCorruptAndConcurrent(t *testing.T) {
	cacheDir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheDir)
	statFile := filepath.Join(cacheDir, "dartgo", "format-stat-v1.bin")

	work := t.TempDir()
	path := filepath.Join(work, "a.dart")
	write(t, path, "var x = f(argumentOne, argumentTwo, argumentThree);\n")
	time.Sleep(35 * time.Millisecond)

	// Populate stat index at default width 80 (clean).
	var out1, err1 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", path}, os.Stdin, &out1, &err1); rc != 0 {
		t.Fatalf("width 80 failed: exit %d, stderr %q", rc, &err1)
	}

	// Changing --page-width=40 must miss stat index and report changed (exit 1).
	var out2, err2 bytes.Buffer
	if rc := Run([]string{"--output=none", "--set-exit-if-changed", "--page-width=40", path}, os.Stdin, &out2, &err2); rc != 1 {
		t.Fatalf("width 40 hit stale width-80 stat entry! exit %d, stdout %q", rc, &out2)
	}

	// Changing envHash (binary/SDK upgrade) discards the entire stat index.
	validBytes, err := os.ReadFile(statFile)
	if err != nil {
		t.Fatal(err)
	}
	otherEnv := statIndexEnvHash()
	otherEnv[0] ^= 0xff
	if _, _, _, ok := parseStatIndexBytes(validBytes, otherEnv); ok {
		t.Fatal("stat index accepted mismatched envHash")
	}

	// Corrupt stat index variants recover cleanly.
	for name, bad := range map[string][]byte{
		"truncated": validBytes[:len(validBytes)-1],
		"bad_magic": func() []byte { b := slices.Clone(validBytes); b[0] = 'X'; return b }(),
		"bad_ver": func() []byte {
			b := slices.Clone(validBytes)
			binary.LittleEndian.PutUint32(b[8:12], 99)
			return b
		}(),
		"bad_crc": func() []byte { b := slices.Clone(validBytes); b[len(b)-1] ^= 0xff; return b }(),
	} {
		t.Run("corrupt_"+name, func(t *testing.T) {
			if err := os.WriteFile(statFile, bad, 0o644); err != nil {
				t.Fatal(err)
			}
			var out, errBuf bytes.Buffer
			if rc := Run([]string{"--output=none", "--set-exit-if-changed", path}, os.Stdin, &out, &errBuf); rc != 0 || errBuf.Len() != 0 {
				t.Fatalf("corrupt %s failed: exit %d, stderr %q", name, rc, &errBuf)
			}
		})
	}

	// Concurrent stat index saves serialize under flock and preserve all entries.
	concFile := filepath.Join(t.TempDir(), "format-stat-v1.bin")
	files := make([]string, 8)
	for i := range files {
		files[i] = filepath.Join(work, fmt.Sprintf("c%d.dart", i))
		write(t, files[i], "void ok() {}\n")
	}
	time.Sleep(35 * time.Millisecond)

	var wg sync.WaitGroup
	optHash := formatOptionsHash(format.Options{LanguageVersion: format.LatestLanguageVersion})
	readNow := time.Now().UnixNano()
	for i, fp := range files {
		wg.Add(1)
		go func(id int, p string) {
			defer wg.Done()
			st, err := os.Stat(p)
			if err != nil {
				t.Errorf("stat %d: %v", id, err)
				return
			}
			idx := loadStatIndex(concFile, statIndexEnvHash())
			idx.put(st, optHash, cacheStatusClean, readNow)
			if err := idx.save(); err != nil {
				t.Errorf("save %d: %v", id, err)
			}
		}(i, fp)
	}
	wg.Wait()

	data, err := os.ReadFile(concFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, count, _, ok := parseStatIndexBytes(data, statIndexEnvHash()); !ok || count != len(files) {
		t.Fatalf("concurrent stat index saves lost entries: ok=%v count=%d want=%d", ok, count, len(files))
	}
}

func TestFormatStatIndexExplicitOverrideProtection(t *testing.T) {
	work := t.TempDir()
	dartFile := filepath.Join(work, "ok.dart")
	write(t, dartFile, "void ok() {}\n")
	time.Sleep(35 * time.Millisecond)

	// Existing non-cache file at <DARTGO_FORMAT_CACHE>.stat must not be overwritten.
	cacheDir := t.TempDir()
	cachePath := filepath.Join(cacheDir, "custom.bin")
	statPath := cachePath + ".stat"
	const origStat = "not a stat index\n"
	write(t, statPath, origStat)
	staleUnrelated := filepath.Join(cacheDir, ".format-stat-v1-keep.tmp")
	write(t, staleUnrelated, "keep")
	old := time.Now().Add(-10 * time.Minute)
	if err := os.Chtimes(staleUnrelated, old, old); err != nil {
		t.Fatal(err)
	}

	t.Setenv("DARTGO_FORMAT_CACHE", cachePath)
	var out, errBuf bytes.Buffer
	if rc := Run([]string{"--output=none", dartFile}, os.Stdin, &out, &errBuf); rc != 0 || errBuf.Len() != 0 {
		t.Fatalf("run failed: exit %d, stderr %q", rc, &errBuf)
	}
	if got, _ := os.ReadFile(statPath); string(got) != origStat {
		t.Fatalf("explicit .stat non-cache file was overwritten: %q", got)
	}
	if _, err := os.Stat(statPath + ".lock"); !os.IsNotExist(err) {
		t.Fatalf("unexpected lock file next to non-cache .stat file: %v", err)
	}
	if got, err := os.ReadFile(staleUnrelated); err != nil || string(got) != "keep" {
		t.Fatalf("explicit override pruned unrelated temp file: err=%v got=%q", err, got)
	}
}
