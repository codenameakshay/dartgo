//go:build unix

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
	"github.com/codenameakshay/dartgo/internal/link"
)

func TestAnalyzeDaemonReusesSharedLinksAcrossEditsAndPackages(t *testing.T) {
	sdk, store := setupRealAnalyzeEnv(t)

	sockDir, err := os.MkdirTemp("/tmp", "dg-ad-it-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "worker.sock")

	shared := link.NewShared()
	done := make(chan error, 1)
	go func() {
		done <- analyzecache.ServeDaemon(sock, 5*time.Second, func(req analyzecache.DaemonRequest) ([]analyzecache.FinalItem, error) {
			items, err := collectAnalyzeLocal(req.TargetItems, req.SDK, req.UsePlugins, store, shared)
			if err != nil {
				return nil, err
			}
			return toCachedFinalItems(items), nil
		}, nil)
	}()
	t.Cleanup(func() {
		// Trigger quick shutdown by removing nothing; let idle or test exit finish.
	})

	// Wait for daemon readiness.
	ready := false
	for range 100 {
		if _, _, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{}, false); ok {
			ready = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !ready {
		t.Fatal("daemon did not become ready")
	}

	makePkg := func(name string, files map[string]string) string {
		dir := t.TempDir()
		for rel, content := range files {
			full := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
		}
		writePkgConfig(t, dir, []map[string]string{
			{"name": name, "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.13"},
		})
		return dir
	}

	callAndCompare := func(dir string) []analyzecache.FinalItem {
		t.Helper()
		got, aerr, ok := analyzecache.CallDaemon(sock, analyzecache.DaemonRequest{
			TargetItems: []string{dir},
			SDK:         sdk,
			UsePlugins:  true,
			CacheDir:    store.Dir(),
		}, false)
		if !ok || aerr != nil {
			t.Fatalf("CallDaemon(%s) failed: ok=%v err=%v", dir, ok, aerr)
		}
		wantItems, err := collectAnalyzeLocal([]string{dir}, sdk, true, nil, nil)
		if err != nil {
			t.Fatalf("uncached collectAnalyzeLocal failed: %v", err)
		}
		want := toCachedFinalItems(wantItems)
		if len(got) != len(want) || (len(got) > 0 && !reflect.DeepEqual(got, want)) {
			t.Fatalf("daemon vs uncached mismatch:\ndaemon:   %+v\nuncached: %+v", got, want)
		}
		return got
	}

	pkg1 := makePkg("pkg_one", map[string]string{
		"pubspec.yaml": "name: pkg_one\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/a.dart":   "int a() => 1;\n",
		"lib/b.dart":   "int b() => 2;\n",
		"lib/c.dart":   "import 'b.dart';\nint c() => b() + 1;\n",
	})

	// 1. Cold run populates shared SDK cycles.
	if items := callAndCompare(pkg1); len(items) != 0 {
		t.Fatalf("expected 0 issues on clean pkg1, got %+v", items)
	}
	reusedAfterCold := shared.Reused()

	// 2. Single-file edit on c.dart introduces type error; SDK cycles are reused!
	_ = os.WriteFile(filepath.Join(pkg1, "lib", "c.dart"), []byte("import 'b.dart';\nString c() => b();\n"), 0644)
	items := callAndCompare(pkg1)
	if len(items) != 1 || items[0].Code != "return_of_invalid_type" {
		t.Fatalf("expected return_of_invalid_type after c.dart edit, got %+v", items)
	}
	if shared.Reused() <= reusedAfterCold {
		t.Fatalf("expected shared SDK cycles to be reused on edit (reused=%d, before=%d)", shared.Reused(), reusedAfterCold)
	}

	// 3. Edit b.dart (imported by c.dart) -> c.dart must see updated return type!
	reusedBeforeDepEdit := shared.Reused()
	_ = os.WriteFile(filepath.Join(pkg1, "lib", "b.dart"), []byte("String b() => 'fixed';\n"), 0644)
	if items := callAndCompare(pkg1); len(items) != 0 {
		t.Fatalf("expected 0 issues after b.dart returns String, got %+v", items)
	}
	if shared.Reused() <= reusedBeforeDepEdit {
		t.Fatalf("expected shared SDK cycles reused on dep edit")
	}

	// 4. Separate package (monorepo jump) reuses hot SDK cycles!
	reusedBeforePkg2 := shared.Reused()
	pkg2 := makePkg("pkg_two", map[string]string{
		"pubspec.yaml":  "name: pkg_two\nenvironment:\n  sdk: '>=3.0.0 <4.0.0'\n",
		"lib/main.dart": "import 'dart:async';\nvoid run() {}\n",
	})
	items2 := callAndCompare(pkg2)
	if len(items2) != 1 || !strings.Contains(items2[0].Code, "unused_import") {
		t.Fatalf("expected unused_import on pkg2, got %+v", items2)
	}
	if shared.Reused() <= reusedBeforePkg2 {
		t.Fatalf("expected monorepo pkg2 to reuse hot SDK cycles (reused=%d, before=%d)", shared.Reused(), reusedBeforePkg2)
	}
}
