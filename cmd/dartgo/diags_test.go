package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/libanalyzer"
)

func writeDiagsFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestVerifierPanicDoesNotFailOtherLibraries(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	dir := writeDiagsFixture(t, map[string]string{
		"a.dart":      "part 'a_part.dart';\n",
		"a_part.dart": "part of 'a.dart';\n",
		"empty.dart":  "",
		"z.dart":      "library other;\nimport 'missing.dart';\n",
	})
	part := filepath.Join(dir, "a_part.dart")
	libanalyzer.Register(libanalyzer.Step{
		Name: "TestPanic", Order: libanalyzer.OrderErrorVerifier,
		File: func(_ *libanalyzer.Library, f *libanalyzer.File) {
			if f.Path == part {
				panic("verifier failed")
			}
		},
	})

	var got bytes.Buffer
	err := runDiags(&got, "dump", dir, sdk, nil, false)
	if err == nil || !strings.Contains(err.Error(), part) || !strings.Contains(err.Error(), "TestPanic: verifier failed") {
		t.Fatalf("error = %v, want part path and verifier failure", err)
	}
	output := got.String()
	if strings.Contains(output, "// file: a") || !strings.Contains(output, "// file: empty.dart\n") ||
		!strings.Contains(output, "// file: z.dart\n") || !strings.Contains(output, "\turi_does_not_exist\tERROR\t") {
		t.Fatalf("expected successful libraries only, got:\n%s", output)
	}
}
