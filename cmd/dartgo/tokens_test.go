package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRunHashRejectsFileRoot(t *testing.T) {
	for _, name := range []string{"input.dart", "input.txt"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			if err := os.WriteFile(path, []byte("var answer = 42;\n"), 0o600); err != nil {
				t.Fatal(err)
			}

			var out bytes.Buffer
			if err := runHash(&out, path, tokenDump); err == nil {
				t.Fatal("runHash() error = nil, want a non-directory root error")
			}
			if out.Len() != 0 {
				t.Fatalf("runHash() wrote %q for a non-directory root", out.String())
			}
		})
	}
}
