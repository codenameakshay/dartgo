package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

type robustnessFeatures struct{}

func (robustnessFeatures) IsExperimentEnabled(flag ExperimentalFlag) bool {
	return flag.IsEnabledByDefault()
}

// TestMalformedRealSourcesDoNotPanicOrHang guards the parser's recovery path
// against truncation and byte corruption of real Dart source fixtures.
func TestMalformedRealSourcesDoNotPanicOrHang(t *testing.T) {
	paths, err := filepath.Glob("../../testdata/errors/*.dart")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no real Dart source fixtures found")
	}
	home, _ := os.UserHomeDir()
	sdk := os.Getenv("DARTGO_SDK")
	if sdk == "" {
		sdk = filepath.Join(home, ".cache", "dartgo", "sdk")
	}
	for _, path := range []string{
		filepath.Join(sdk, "tests/language/records/simple/literals_and_field_access_test.dart"),
		filepath.Join(sdk, "tests/language/dot_shorthands/constructor/constructor_cascade_test.dart"),
		filepath.Join(home, "fvm/versions/stable/packages/flutter/lib/src/material/button.dart"),
	} {
		if _, err := os.Stat(path); err == nil {
			paths = append(paths, path)
		}
	}

	total := 0
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(filepath.Base(path), ".dart")
		cases := map[string][]byte{"original": data}
		for _, cut := range uniqueOffsets(len(data), 0, 1, len(data)/4, len(data)/2, 3*len(data)/4, len(data)-1) {
			cases["truncated-"+itoa(cut)] = data[:cut]
		}
		mutationOffsets := []int{0, len(data) / 3, len(data) / 2, 2 * len(data) / 3, len(data) - 1}
		for i := 1; i < 16; i++ {
			mutationOffsets = append(mutationOffsets, i*len(data)/16)
		}
		for i, offset := range uniqueOffsets(len(data), mutationOffsets...) {
			mutated := append([]byte(nil), data...)
			mutated[offset] = []byte{0xff, '(', '}', ';', 0, '\''}[i%6]
			if mutated[offset] == data[offset] {
				mutated[offset] ^= 0xff
			}
			cases["mutated-"+itoa(offset)] = mutated
		}

		names := make([]string, 0, len(cases))
		for name := range cases {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, caseName := range names {
			input := cases[caseName]
			total++
			t.Run(name+"/"+caseName, func(t *testing.T) {
				done := make(chan error, 1)
				go func() {
					defer func() {
						if value := recover(); value != nil {
							done <- fmt.Errorf("parser panicked: %v\n%s", value, debug.Stack())
						}
					}()
					scan := scanner.Scan(input, BuildScannerConfiguration(robustnessFeatures{}), true, nil, false)
					if end := NewParser(&NopListener{}, robustnessFeatures{}, true).ParseUnit(scan.Tokens); end == nil || !end.IsEOF() {
						done <- fmt.Errorf("parser returned %v before reaching EOF", end)
						return
					}
					done <- nil
				}()
				select {
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
				case <-time.After(2 * time.Second):
					t.Fatal("scanner/parser did not finish within 2s")
				}
			})
		}
	}
	t.Logf("parsed %d originals, truncations, and mutations from %d files", total, len(paths))
}

func uniqueOffsets(length int, offsets ...int) []int {
	seen := make(map[int]bool, len(offsets))
	result := make([]int, 0, len(offsets))
	for _, offset := range offsets {
		if offset >= 0 && offset < length && !seen[offset] {
			seen[offset] = true
			result = append(result, offset)
		}
	}
	return result
}
