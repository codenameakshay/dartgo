package analyzecache

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
)

func TestDisabledAndDefaultDir(t *testing.T) {
	t.Setenv("DARTGO_NO_CACHE", "1")
	if !Disabled() {
		t.Fatal("expected Disabled() == true for DARTGO_NO_CACHE=1")
	}
	if dir := DefaultDir(); dir != "" {
		t.Fatalf("expected empty DefaultDir when disabled, got %q", dir)
	}
	if s := Open("dev", "/nonexistent"); s != nil {
		t.Fatalf("expected nil Store when disabled, got %+v", s)
	}

	t.Setenv("DARTGO_NO_CACHE", "true")
	if !Disabled() {
		t.Fatal("expected Disabled() == true for DARTGO_NO_CACHE=true")
	}

	tmp := t.TempDir()
	t.Setenv("DARTGO_NO_CACHE", "")
	t.Setenv("XDG_CACHE_HOME", tmp)
	if Disabled() {
		t.Fatal("expected Disabled() == false when DARTGO_NO_CACHE is empty")
	}
	want := filepath.Join(tmp, "dartgo", "analyze-v1")
	if got := DefaultDir(); got != want {
		t.Fatalf("DefaultDir() = %q, want %q", got, want)
	}
}

func TestBinaryAndSDKFingerprints(t *testing.T) {
	b1 := BinaryFingerprint("v1.0.0")
	b2 := BinaryFingerprint("v1.0.1")
	if b1 == b2 {
		t.Fatal("BinaryFingerprint must change when version changes")
	}

	sdkRoot := t.TempDir()
	sdk := filepath.Join(sdkRoot, "bin", "cache", "dart-sdk")
	if err := os.MkdirAll(filepath.Join(sdk, "lib", "_internal"), 0755); err != nil {
		t.Fatal(err)
	}
	verFile := filepath.Join(sdk, "version")
	flutterVer := filepath.Join(sdkRoot, "bin", "cache", "flutter.version.json")
	if err := os.WriteFile(verFile, []byte("3.14.0\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(flutterVer, []byte(`{"frameworkVersion":"3.50.1"}`), 0644); err != nil {
		t.Fatal(err)
	}

	s1 := SDKFingerprint(sdk)
	if err := os.WriteFile(verFile, []byte("3.14.1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	s2 := SDKFingerprint(sdk)
	if s1 == s2 {
		t.Fatal("SDKFingerprint must change when sdk/version changes")
	}
	if err := os.WriteFile(flutterVer, []byte(`{"frameworkVersion":"3.50.2"}`), 0644); err != nil {
		t.Fatal(err)
	}
	s3 := SDKFingerprint(sdk)
	if s2 == s3 {
		t.Fatal("SDKFingerprint must change when flutter.version.json changes")
	}
	engineVer := filepath.Join(sdkRoot, "bin", "internal", "engine.version")
	if err := os.MkdirAll(filepath.Dir(engineVer), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(engineVer, []byte("eng-3502\n"), 0644); err != nil {
		t.Fatal(err)
	}
	s4 := SDKFingerprint(sdk)
	cacheDir := t.TempDir()
	sockA := DaemonSocketPath("v1.0.0", sdk, cacheDir)
	if err := os.WriteFile(engineVer, []byte("eng-3504\n"), 0644); err != nil {
		t.Fatal(err)
	}
	s5 := SDKFingerprint(sdk)
	sockB := DaemonSocketPath("v1.0.0", sdk, cacheDir)
	if s4 == s5 {
		t.Fatal("SDKFingerprint must change when bin/internal/engine.version changes")
	}
	if sockA == sockB {
		t.Fatal("DaemonSocketPath must change when bin/internal/engine.version changes")
	}
}

func TestCodecContextAndLibraryRoundTripAndCorruption(t *testing.T) {
	urlStr := "https://dart.dev/diagnostics/example"
	ctxEntry := &ContextEntry{
		WatchedDirs: []WatchedDir{
			{Path: "/proj/lib", EntriesHash: [32]byte{1, 2, 3}},
		},
		WatchedFiles: []WatchedFile{
			{Path: "/proj/lib/a.dart", Exists: true, Size: 42, ContentHash: [32]byte{4, 5, 6}},
			{Path: "/proj/lib/missing.dart", Exists: false},
		},
		WatchedProbes: []WatchedProbe{
			{Path: "/proj/assets/logo.png", Kind: ProbeAssetExists},
			{Path: "/proj/lib/fix_data", Kind: ProbeNotDir},
		},
		Items: []FinalItem{
			{
				File:     "/proj/lib/a.dart",
				Line:     12,
				Column:   5,
				Severity: diagnostic.SeverityWarning,
				Message:  "Unused import.\nTry removing the import.",
				Code:     "unused_import",
			},
		},
	}

	encoded := encodeContextEntry(ctxEntry)
	decoded, err := decodeContextEntry(encoded)
	if err != nil {
		t.Fatalf("decodeContextEntry failed: %v", err)
	}
	if !reflect.DeepEqual(decoded, ctxEntry) {
		t.Fatalf("context round-trip mismatch:\ngot:  %+v\nwant: %+v", decoded, ctxEntry)
	}

	// Corrupt every kind of byte: magic, version, payload, checksum, truncation, trailing byte.
	for _, tc := range []struct {
		name string
		mut  func([]byte) []byte
	}{
		{"empty", func([]byte) []byte { return nil }},
		{"truncated", func(b []byte) []byte { return b[:len(b)-5] }},
		{"magic", func(b []byte) []byte { b[0] ^= 0xff; return b }},
		{"version", func(b []byte) []byte { b[4] ^= 0x01; return b }},
		{"payload", func(b []byte) []byte { b[10] ^= 0x80; return b }},
		{"checksum", func(b []byte) []byte { b[len(b)-1] ^= 0x01; return b }},
		{"trailing", func(b []byte) []byte { return append(b, 0x00) }},
	} {
		t.Run("ctx/"+tc.name, func(t *testing.T) {
			dup := append([]byte(nil), encoded...)
			if _, err := decodeContextEntry(tc.mut(dup)); err == nil {
				t.Fatalf("expected corruption error for %s", tc.name)
			}
		})
	}

	libFiles := []CachedLibFile{
		{
			Path:        "/proj/lib/clean.dart",
			LineStarts:  []int{0, 10, 20},
			Diagnostics: nil, // lineStarts intentionally omitted when no diagnostics
		},
		{
			Path:       "/proj/lib/warn.dart",
			LineStarts: []int{0, 18, 45, 100},
			Diagnostics: []CachedDiagnostic{
				{
					CodeName:       "unused_import",
					CodeUniqueName: "",
					CodeType:       diagnostic.TypeStaticWarning,
					Offset:         20,
					Length:         12,
					Message:        "Unused import: 'dart:async'.",
					Correction:     "Try removing the import directive.",
					ContextMessages: []diagnostic.DiagnosticMessage{
						{FilePath: "/proj/lib/warn.dart", Offset: 0, Length: 5, Message: "ctx1", URL: nil},
						{FilePath: "/proj/lib/other.dart", Offset: 7, Length: 3, Message: "ctx2", URL: &urlStr},
					},
				},
			},
		},
	}
	encLib := encodeLibEntry(libFiles)
	decLib, err := decodeLibEntry(encLib)
	if err != nil {
		t.Fatalf("decodeLibEntry failed: %v", err)
	}
	wantLib := append([]CachedLibFile(nil), libFiles...)
	wantLib[0].LineStarts = nil
	if !reflect.DeepEqual(decLib, wantLib) {
		t.Fatalf("lib round-trip mismatch:\ngot:  %+v\nwant: %+v", decLib, wantLib)
	}
	for i := range encLib {
		// Spot-check bit flips at start, middle, end.
		if i != 0 && i != 4 && i != len(encLib)/2 && i != len(encLib)-1 {
			continue
		}
		dup := append([]byte(nil), encLib...)
		dup[i] ^= 0x55
		if _, err := decodeLibEntry(dup); err == nil {
			t.Fatalf("expected corruption error flipping byte %d", i)
		}
	}
}

func TestVerifyFileDetectsSameSizeAndMtimeEdit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.dart")
	if err := os.WriteFile(p, []byte("int x = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	st1, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	sz, sum, exists, err := hashFile(p)
	if err != nil || !exists {
		t.Fatalf("hashFile failed: exists=%v err=%v", exists, err)
	}
	if !verifyFile(p, true, sz, sum) {
		t.Fatal("expected verifyFile hit for unchanged file")
	}

	// Overwrite with same length AND restore exact mtime.
	if err := os.WriteFile(p, []byte("int x = 2;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, st1.ModTime(), st1.ModTime()); err != nil {
		t.Fatal(err)
	}
	if verifyFile(p, true, sz, sum) {
		t.Fatal("verifyFile must reject content change even with identical size and mtime")
	}

	// Missing file verification.
	missing := filepath.Join(dir, "missing.dart")
	if !verifyFile(missing, false, 0, [32]byte{}) {
		t.Fatal("expected verifyFile hit for absent file")
	}
	if err := os.WriteFile(missing, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	if verifyFile(missing, false, 0, [32]byte{}) {
		t.Fatal("verifyFile must reject absent file that was later created")
	}
}

func TestHashDirDetectsFileAddDeleteRenameAndSymlinkChange(t *testing.T) {
	dir := t.TempDir()
	h0, ok := hashDir(dir)
	if !ok {
		t.Fatal("hashDir failed on empty dir")
	}

	f1 := filepath.Join(dir, "a.dart")
	if err := os.WriteFile(f1, []byte("void main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	h1, ok := hashDir(dir)
	if !ok || h1 == h0 {
		t.Fatal("hashDir must change when a file is added")
	}

	f2 := filepath.Join(dir, "b.dart")
	if err := os.Rename(f1, f2); err != nil {
		t.Fatal(err)
	}
	h2, ok := hashDir(dir)
	if !ok || h2 == h1 {
		t.Fatal("hashDir must change when a file is renamed")
	}

	if err := os.Remove(f2); err != nil {
		t.Fatal(err)
	}
	h3, ok := hashDir(dir)
	if !ok || h3 != h0 {
		t.Fatal("hashDir should return to original digest after file removal")
	}

	// Symlink target change must change directory hash.
	targetA := filepath.Join(t.TempDir(), "a.dart")
	targetB := filepath.Join(t.TempDir(), "b.dart")
	_ = os.WriteFile(targetA, []byte("int a = 1;\n"), 0644)
	_ = os.WriteFile(targetB, []byte("int b = 2;\n"), 0644)
	link := filepath.Join(dir, "link.dart")
	if err := os.Symlink(targetA, link); err != nil {
		t.Fatal(err)
	}
	hs1, ok := hashDir(dir)
	if !ok {
		t.Fatal("hashDir failed with symlink")
	}
	_ = os.Remove(link)
	if err := os.Symlink(targetB, link); err != nil {
		t.Fatal(err)
	}
	hs2, ok := hashDir(dir)
	if !ok || hs2 == hs1 {
		t.Fatal("hashDir must change when symlink target changes")
	}
}

func TestStoreCorruptCacheFileRecovers(t *testing.T) {
	cacheDir := t.TempDir()
	sdkDir := t.TempDir()
	s := OpenAt(cacheDir, "v1", sdkDir)

	key := [32]byte{9, 8, 7}
	want := []CachedLibFile{{Path: "/a.dart", Diagnostics: nil}}
	s.SaveLib(key, want)
	got, ok := s.LookupLib(key)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("LookupLib hit failed: ok=%v got=%+v", ok, got)
	}

	// Corrupt file on disk.
	p := s.entryPath("lib", key)
	if err := os.WriteFile(p, []byte("corrupt-garbage"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.LookupLib(key); ok {
		t.Fatal("expected cache miss on corrupt lib entry")
	}
	// Overwriting recovers cleanly.
	s.SaveLib(key, want)
	if got, ok := s.LookupLib(key); !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("expected clean recovery after rewrite: ok=%v got=%+v", ok, got)
	}

	// Ensure mtime helper does not panic.
	if st, err := os.Stat(p); err == nil {
		_ = statCtimeNano(st)
		_ = st.ModTime().Before(time.Now().Add(time.Minute))
	}
}

func TestStorePruneEnforcesEntryAndByteCaps(t *testing.T) {
	cacheDir := t.TempDir()
	sdkDir := t.TempDir()
	s := OpenAt(cacheDir, "v1", sdkDir)

	now := time.Now()
	var ctxKeys [][32]byte
	for i := range 5 {
		k := [32]byte{1, byte(i)}
		ctxKeys = append(ctxKeys, k)
		p := s.entryPath("ctx", k)
		if err := writeAtomic(p, encodeContextEntry(&ContextEntry{
			WatchedProbes: []WatchedProbe{{Path: "/a", Kind: ProbeAbsent}},
		})); err != nil {
			t.Fatal(err)
		}
		mt := now.Add(time.Duration(i-10) * time.Minute)
		_ = os.Chtimes(p, mt, mt)
	}

	var libKeys [][32]byte
	for i := range 6 {
		k := [32]byte{2, byte(i)}
		libKeys = append(libKeys, k)
		p := s.entryPath("lib", k)
		if err := writeAtomic(p, encodeLibEntry([]CachedLibFile{{Path: "/f.dart"}})); err != nil {
			t.Fatal(err)
		}
		mt := now.Add(time.Duration(i-10) * time.Minute)
		_ = os.Chtimes(p, mt, mt)
	}

	// Stale .tmp-* files from crashed runs should also be removed by Prune, while
	// fresh in-flight .tmp-* files are left untouched.
	staleTmp := filepath.Join(s.dir, "ctx", "01", ".tmp-stale")
	freshTmp := filepath.Join(s.dir, "ctx", "01", ".tmp-fresh")
	_ = os.WriteFile(staleTmp, []byte("x"), 0644)
	_ = os.WriteFile(freshTmp, []byte("y"), 0644)
	oldTime := now.Add(-10 * time.Minute)
	_ = os.Chtimes(staleTmp, oldTime, oldTime)

	// Enforce entry-count caps: keep 2 newest ctx and 3 newest lib.
	s.Prune(2, 3, 1<<20)
	if _, err := os.Stat(staleTmp); !os.IsNotExist(err) {
		t.Fatalf("stale .tmp-* file should have been removed by Prune")
	}
	if _, err := os.Stat(freshTmp); err != nil {
		t.Fatalf("fresh .tmp-* file should not have been removed by Prune: %v", err)
	}
	for i, k := range ctxKeys {
		_, err := os.Stat(s.entryPath("ctx", k))
		wantExist := i >= 3
		if (err == nil) != wantExist {
			t.Fatalf("ctx[%d] exist=%v, want %v", i, err == nil, wantExist)
		}
	}
	for i, k := range libKeys {
		_, err := os.Stat(s.entryPath("lib", k))
		wantExist := i >= 3
		if (err == nil) != wantExist {
			t.Fatalf("lib[%d] exist=%v, want %v", i, err == nil, wantExist)
		}
	}

	// Enforce tight byte cap: must evict remaining entries until <= 80 bytes.
	s.Prune(10, 10, 80)
	var remaining int64
	for _, k := range ctxKeys {
		if st, err := os.Stat(s.entryPath("ctx", k)); err == nil {
			remaining += st.Size()
		}
	}
	for _, k := range libKeys {
		if st, err := os.Stat(s.entryPath("lib", k)); err == nil {
			remaining += st.Size()
		}
	}
	if remaining > 80 {
		t.Fatalf("remaining bytes after byte-cap Prune = %d, want <= 80", remaining)
	}
}

func TestModifiedAtOrAfterAllowsForTheClockTick(t *testing.T) {
	cutoff := time.Unix(1000, 500_000_000)
	for ago, want := range map[time.Duration]bool{0: true, 10 * time.Millisecond: true, 30 * time.Millisecond: false} {
		if got := modifiedAtOrAfter(cutoff.Add(-ago), cutoff); got != want {
			t.Errorf("a file time %v before the start of the run: %v, want %v", ago, got, want)
		}
	}
}
