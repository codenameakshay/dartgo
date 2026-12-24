package lint

import (
	"os"
	"os/exec"
	"sync"
	"testing"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
)

// The rules and steps are registered on first use, so the first libraries of a process must get
// every step too. Other tests may already have registered them, so this runs in a new process.
func TestFirstLibrariesGetEveryLintStep(t *testing.T) {
	const child = "DARTGO_TEST_FIRST_LIBRARIES"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestFirstLibrariesGetEveryLintStep$")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const source = "// ignore: unused_local_variable\nvoid f() {}\n"
	var wg sync.WaitGroup
	for range 8 { // the analyze worker checks libraries concurrently
		wg.Go(func() {
			set := features.Latest()
			res := astbuilder.ParseFile(source, set, set, features.Version{Major: 3, Minor: 14})
			f := &libanalyzer.File{Path: "test.dart", Content: source, Unit: res.Unit, Reporter: diagnostic.NewReporter()}
			o := testOptions{rules: []string{codeUnnecessaryIgnore.Name}}
			out, err := libanalyzer.Analyze(&libanalyzer.Library{Files: []*libanalyzer.File{f}, Options: o}, nil)
			if err != nil {
				t.Error(err)
			} else if got := out[f]; len(got) != 1 || got[0].Code.Name != codeUnnecessaryIgnore.Name {
				t.Errorf("want one unnecessary_ignore, got %+v", got)
			}
		})
	}
	wg.Wait()
}
