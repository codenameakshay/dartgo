package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/codenameakshay/dartgo/internal/analyzecache"
)

// TestAnalyzeEditFuzz makes random edits in a copy of a project and compares the worker
// with a cold run after each. DARTGO_EDIT_FUZZ is the copy, which it changes;
// DARTGO_EDIT_FUZZ_SECONDS and _SEED are optional.
func TestAnalyzeEditFuzz(t *testing.T) {
	root := os.Getenv("DARTGO_EDIT_FUZZ")
	if root == "" {
		t.Skip("DARTGO_EDIT_FUZZ is not set")
	}
	number := func(name string, or int64) int64 {
		if n, err := strconv.ParseInt(os.Getenv(name), 10, 64); err == nil {
			return n
		}
		return or
	}
	seed := number("DARTGO_EDIT_FUZZ_SEED", time.Now().UnixNano())
	r := rand.New(rand.NewSource(seed))
	sdk := dartSDK("")
	p := &editProject{t: t, root: root, sdk: sdk, store: analyzecache.OpenAt(t.TempDir(), "test", sdk)}
	restart := func() {
		p.worker = newWorkerState()
		p.store.UseHashes(p.worker.hashes)
	}
	restart()
	files := map[string]string{} // the original text
	var names []string
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() && strings.HasPrefix(d.Name(), ".") && path != root {
			return filepath.SkipDir
		}
		if strings.HasSuffix(path, ".dart") && d.Type().IsRegular() {
			b, _ := os.ReadFile(path)
			rel, _ := filepath.Rel(root, path)
			files[rel], names = string(b), append(names, rel)
		}
		return nil
	})
	p.check("before")
	changed := map[string]bool{}
	var log []string
	reused, runs := int64(0), 0
	for deadline := time.Now().Add(time.Duration(number("DARTGO_EDIT_FUZZ_SECONDS", 60)) * time.Second); time.Now().Before(deadline) && !t.Failed(); runs++ {
		for range 1 + r.Intn(3) {
			rel := names[r.Intn(len(names))]
			path := filepath.Join(root, rel)
			b, err := os.ReadFile(path)
			text, what := string(b), "restore"
			if err != nil || changed[rel] && r.Intn(3) == 0 {
				text = files[rel]
				delete(changed, rel)
			} else {
				text, what = fuzzEdit(r, text, files[names[r.Intn(len(names))]])
				changed[rel] = true
			}
			switch {
			case what == "delete":
				os.Remove(path)
			case r.Intn(4) == 0:
				what += " by rename"
				os.WriteFile(path+".tmp", []byte(text), 0o644)
				os.Rename(path+".tmp", path)
			default:
				os.WriteFile(path, []byte(text), 0o644)
			}
			log = append(log, rel+": "+what)
		}
		if r.Intn(12) == 0 {
			log = append(log, "new worker")
			restart()
		}
		if len(changed) > 12 {
			for rel := range changed {
				os.WriteFile(filepath.Join(root, rel), []byte(files[rel]), 0o644)
			}
			clear(changed)
			log = append(log, "restore all")
		}
		hits := p.store.Stats.LibHits.Load()
		p.check(fmt.Sprintf("seed %d run %d: %s", seed, runs, strings.Join(log[max(0, len(log)-12):], "; ")))
		reused += p.store.Stats.LibHits.Load() - hits
		daemonHousekeeping(&p.worker)
		p.store.UseHashes(p.worker.hashes)
	}
	t.Logf("%s: seed %d, %d runs, %d results reused, %d analyzed, %d MiB live", root, seed, runs, reused, p.store.Stats.LibMisses.Load(), liveHeap()>>20)
	runtime.KeepAlive(p.worker)
}

var (
	fuzzToken   = regexp.MustCompile(`(?s)//[^\n]*|/\*.*?\*/|'[^'\n]*'|"[^"\n]*"|\w+|[^\s\w]`)
	fuzzLiteral = regexp.MustCompile(`\b\d+\b|\btrue\b|\bfalse\b|\bnull\b|'[^'\n$]*'`)
	fuzzLine    = regexp.MustCompile(`(?m)^(import|export|part) .*;\n`)
	fuzzWord    = regexp.MustCompile(`\b(int|String|double|bool|void|dynamic|final|const|static|late|required|async|super|this|override|abstract|sealed|class|mixin)\b`)
)

// fuzzEdit returns text with one edit; other is another file's text.
func fuzzEdit(r *rand.Rand, text, other string) (edited, what string) {
	pick := func(re *regexp.Regexp, s string) []int {
		if all := re.FindAllStringIndex(s, -1); len(all) > 0 {
			return all[r.Intn(len(all))]
		}
		return []int{0, 0}
	}
	put := func(at []int, s string) string { return text[:at[0]] + s + text[at[1]:] }
	choose := func(of ...string) string { return of[r.Intn(len(of))] }
	lines := strings.SplitAfter(text, "\n")
	switch r.Intn(13) {
	case 0:
		at := pick(fuzzToken, text)
		return put(at, ""), fmt.Sprintf("delete token %q", text[at[0]:at[1]])
	case 1:
		a, b := pick(fuzzToken, text), pick(fuzzToken, text)
		return put(a, text[b[0]:b[1]]), fmt.Sprintf("replace %q by %q", text[a[0]:a[1]], text[b[0]:b[1]])
	case 2:
		at := pick(fuzzLiteral, text)
		to := choose("0", "1", "42", "true", "null", "'fuzz'", "''")
		return put(at, to), fmt.Sprintf("literal %q to %s", text[at[0]:at[1]], to)
	case 3, 4:
		i := r.Intn(len(lines))
		lines[i] = choose("// c\n", "/// doc\n", "// ignore_for_file: unused_import\n", "\n\n", "/* c */ ") + lines[i]
		return strings.Join(lines, ""), fmt.Sprintf("comment at line %d", i+1)
	case 5: // move some lines
		i, n, to := r.Intn(len(lines)), 1+r.Intn(8), r.Intn(len(lines))
		moved := append([]string(nil), lines[i:min(i+n, len(lines))]...)
		rest := append(append([]string(nil), lines[:i]...), lines[min(i+n, len(lines)):]...)
		to = min(to, len(rest))
		return strings.Join(rest[:to], "") + strings.Join(moved, "") + strings.Join(rest[to:], ""), fmt.Sprintf("move lines %d+%d to %d", i+1, n, to+1)
	case 6:
		at := pick(fuzzLine, text)
		return put(at, ""), fmt.Sprintf("delete %q", text[at[0]:at[1]])
	case 7:
		at := pick(fuzzLine, other)
		return other[at[0]:at[1]] + text, fmt.Sprintf("add %q", other[at[0]:at[1]])
	case 8:
		at := pick(fuzzWord, text)
		to := choose("int", "String", "dynamic", "final", "const", "static", "super", "async", "late", "mixin", "")
		return put(at, to), fmt.Sprintf("word %q to %q at %d", text[at[0]:at[1]], to, at[0])
	case 9, 10: // a statement in a body, as people edit
		if all := regexp.MustCompile(`\) (async )?\{\n`).FindAllStringIndex(text, -1); len(all) > 0 {
			at := all[r.Intn(len(all))][1]
			s := choose("int fuzz = 1;\n", "super.toString();\n", "print('fuzz');\n", "return null;\n", "/// doc\n")
			return text[:at] + s + text[at:], fmt.Sprintf("statement %q at %d", s, at)
		}
		return text + "\n", "newline"
	case 11:
		s := choose("const fuzzBad = 1 ~/ 0;\n", "@Deprecated('fuzz') int fuzz() => 1;\n", "extension Fuzz on Object { int get fuzz => 1; }\n", "class Fuzz { const Fuzz(dynamic n) : this.of(n ~/ 2); const Fuzz.of(int n); }\nconst fuzz = Fuzz('x');\n", "mixin FuzzM on Object { String toString() => super.toString(); }\n")
		return text + s, fmt.Sprintf("append %q", s)
	}
	if r.Intn(6) == 0 {
		return "", "delete"
	}
	return "// @dart = 3.0\n" + text, "language version"
}
