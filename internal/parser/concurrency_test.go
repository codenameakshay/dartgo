package parser

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

type concurrencyTestExperiments struct{}

func (concurrencyTestExperiments) IsExperimentEnabled(flag ExperimentalFlag) bool {
	return flag.IsEnabledByDefault()
}

func parseConcurrencyTestSource(contents []byte, allowLazyStrings bool) ([]string, bool) {
	configuration := BuildScannerConfiguration(concurrencyTestExperiments{})
	result := scanner.Scan(contents, configuration, true, nil, allowLazyStrings)
	if result.Tokens == nil {
		return nil, false
	}
	listener := &ErrorCollectingListener{}
	last := NewParser(listener, concurrencyTestExperiments{}, false).ParseUnit(result.Tokens)
	if last == nil || !last.IsA(scanner.TokenTypeEof) {
		return nil, false
	}
	signatures := make([]string, 0, len(listener.RecoverableErrors))
	for _, parseError := range listener.RecoverableErrors {
		signatures = append(signatures, parseError.Message.Code.Name+":"+
			strconv.Itoa(parseError.BeginOffset)+":"+strconv.Itoa(parseError.EndOffset))
	}
	return signatures, true
}

// This test is intended to run with -race. It gives each parse its own scanner,
// parser, and listener while deliberately sharing package-level parser and
// scanner tables and diagnostic messages.
func TestConcurrentParsingRealFiles(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "testdata", "errors", "*.dart"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) < 10 {
		t.Fatalf("concurrency corpus has only %d Dart files; want at least 10", len(paths))
	}

	type source struct {
		name string
		text []byte
		want [2][]string
	}
	sources := make([]source, 0, len(paths))
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		src := source{name: path, text: contents}
		for mode := range src.want {
			signatures, reachedEOF := parseConcurrencyTestSource(contents, mode == 0)
			if !reachedEOF {
				t.Fatalf("%s: sequential baseline did not reach EOF (lazy strings=%t)", path, mode == 0)
			}
			src.want[mode] = signatures
		}
		sources = append(sources, src)
	}

	workers := runtime.GOMAXPROCS(0) * 4
	if workers < 16 {
		workers = 16
	}
	if workers > 64 {
		workers = 64
	}
	jobs := make(chan source)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for src := range jobs {
				// Multiple passes make overlap likely even on machines with few cores.
				for pass := 0; pass < 4; pass++ {
					mode := pass % len(src.want)
					got, reachedEOF := parseConcurrencyTestSource(src.text, mode == 0)
					if !reachedEOF {
						t.Errorf("%s: concurrent parse did not reach EOF (lazy strings=%t)", src.name, mode == 0)
						continue
					}
					if len(got) != len(src.want[mode]) {
						t.Errorf("%s: got %d diagnostics, want %d (lazy strings=%t)", src.name, len(got), len(src.want[mode]), mode == 0)
						continue
					}
					for i := range got {
						if got[i] != src.want[mode][i] {
							t.Errorf("%s: diagnostic %d = %q, want %q (lazy strings=%t)", src.name, i, got[i], src.want[mode][i], mode == 0)
							break
						}
					}
				}
			}
		}()
	}
	for _, src := range sources {
		for i := 0; i < workers; i++ {
			jobs <- src
		}
	}
	close(jobs)
	wg.Wait()
}
