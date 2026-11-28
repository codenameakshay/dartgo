package testcli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAssetInputsIncludeVariantsAndMissingFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "2.0x"), 0o755); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(root, "a.png")
	variant := filepath.Join(root, "2.0x", "a.png")
	for _, path := range []string{main, variant} {
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cachedAt := time.Now().Add(time.Second)
	if assetChanged(main, cachedAt) {
		t.Fatal("unchanged variants were stale")
	}
	newer := cachedAt.Add(time.Second)
	if err := os.Chtimes(variant, newer, newer); err != nil {
		t.Fatal(err)
	}
	if !assetChanged(main, cachedAt) {
		t.Fatal("variant edit did not invalidate its main asset")
	}
	if err := os.Remove(main); err != nil {
		t.Fatal(err)
	}
	if !assetChanged(main, newer) {
		t.Fatal("deleting a declared asset did not invalidate the bundle")
	}
}

func TestAssetProbeRebuildsAndDoesNotStampAfterFailure(t *testing.T) {
	root := t.TempDir()
	bundle := filepath.Join(root, "build", assetsDirName)
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(bundle, assetsManifest)
	if err := os.WriteFile(manifest, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	flutter := filepath.Join(root, "flutter")
	script := `#!/bin/sh
test ! -e build/unit_test_assets/AssetManifest.bin || exit 90
if [ "$DARTGO_ASSET_FAIL" = yes ]; then
  echo "asset probe failed" >&2
  exit 1
fi
printf fresh > build/unit_test_assets/AssetManifest.bin
exit 79
`
	if err := os.WriteFile(flutter, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	stamp := filepath.Join(root, "build", assetsStamp)
	if err := os.WriteFile(stamp, []byte("same sdk"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	t.Setenv("DARTGO_ASSET_FAIL", "yes")
	if err := buildAssets(context.Background(), flutter, root, "same sdk", &stderr); err == nil ||
		!strings.Contains(stderr.String(), "asset probe failed") {
		t.Fatalf("failed probe was accepted: err=%v, stderr=%q", err, stderr.String())
	}
	if _, err := os.Stat(stamp); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed probe left a freshness stamp: %v", err)
	}
	if b, err := os.ReadFile(manifest); err != nil || string(b) != "stale" {
		t.Fatalf("failed probe did not restore the old manifest: %q, %v", b, err)
	}
	t.Setenv("DARTGO_ASSET_FAIL", "no")
	if err := buildAssets(context.Background(), flutter, root, "same sdk", &stderr); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(manifest); err != nil || string(b) != "fresh" {
		t.Fatalf("successful probe did not create the manifest: %q, %v", b, err)
	}
	if b, err := os.ReadFile(stamp); err != nil || string(b) != "same sdk" {
		t.Fatalf("successful probe did not stamp the SDK key: %q, %v", b, err)
	}
}
