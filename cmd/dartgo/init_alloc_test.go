package main

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// initAllocsBound is the most heap allocations dartgo's own packages may make during package
// initialisation, before main runs. Every command pays this at startup. It was about 3,670
// before the lazy tables; it is about 600 now, and the bound leaves a little room for small
// new tables. Allocation counts are stable across runs, so this asserts on them, never on time.
const initAllocsBound = 640

// initTraceLine matches one GODEBUG=inittrace=1 line:
// init <package> @<start> ms, <clock> ms clock, <bytes> bytes, <allocs> allocs
var initTraceLine = regexp.MustCompile(`^init (\S+) @\S+ ms, \S+ ms clock, (\d+) bytes, (\d+) allocs$`)

func TestInitAllocationsStayBounded(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary")
	}
	bin := filepath.Join(t.TempDir(), "dartgo")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	cmd := exec.Command(bin, "version")
	cmd.Env = append(os.Environ(), "GODEBUG=inittrace=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("dartgo version: %v\n%s", err, stderr.String())
	}

	allocs, packages := 0, 0
	sc := bufio.NewScanner(&stderr)
	for sc.Scan() {
		m := initTraceLine.FindStringSubmatch(sc.Text())
		if m == nil {
			continue
		}
		// dartgo's own packages are github.com/codenameakshay/dartgo/...; the command is package main.
		if m[1] != "main" && !bytes.HasPrefix([]byte(m[1]), []byte("github.com/codenameakshay/dartgo/")) {
			continue
		}
		n, err := strconv.Atoi(m[3])
		if err != nil {
			t.Fatalf("parse allocs in %q: %v", sc.Text(), err)
		}
		allocs += n
		packages++
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if packages == 0 {
		t.Fatalf("no dartgo lines in the init trace; the GODEBUG=inittrace format may have changed:\n%s", stderr.String())
	}
	if allocs > initAllocsBound {
		t.Errorf("dartgo's packages allocate %d times during init across %d packages, over the bound of %d; "+
			"make the new package-level table lazy (sync.OnceValue) or static", allocs, packages, initAllocsBound)
	}
}
