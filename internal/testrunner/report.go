package testrunner

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/proc"
)

func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0 && (!proc.Windows || proc.EnableANSI(f))
}

func (r *runner) totals() Counts {
	r.mu.Lock()
	states := append([]*ShardState(nil), r.states...)
	r.mu.Unlock()
	var c Counts
	for _, s := range states {
		x := s.Counts()
		c.Passed += x.Passed
		c.Failed += x.Failed
		c.Skipped += x.Skipped
		c.Files += x.Files
	}
	return c
}

// progress prints a compact status line until the returned stop is called.
func (r *runner) progress(files int, start time.Time) (stop func()) {
	tty := isTTY(r.opts.Err)
	every := 10 * time.Second
	if tty {
		every = 250 * time.Millisecond
	}
	quit := make(chan struct{})
	done := make(chan struct{})
	line := func() string {
		c := r.totals()
		return fmt.Sprintf("%s +%d ~%d -%d  files %d/%d", fmtDur(time.Since(start)), c.Passed, c.Skipped, c.Failed, c.Files, files)
	}
	go func() {
		defer close(done)
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-quit:
				if tty {
					r.writeErr("\r\033[K")
				}
				return
			case <-t.C:
				if tty {
					r.writeErr("\r\033[K%s", line())
				} else {
					r.writeErr("%s\n", line())
				}
			}
		}
	}()
	return func() { close(quit); <-done }
}

func fmtDur(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

// indent puts two spaces before every line, as package:test does.
func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}

// WriteResults writes Normalize lines of results to path.
func WriteResults(path string, results []TestResult) error {
	return os.WriteFile(path, []byte(strings.Join(Normalize(results), "\n")+"\n"), 0o644)
}

// NormalizeEventsFile prints Normalize lines for a package:test JSON events
// file, such as one written by `flutter test --file-reporter json:`.
func NormalizeEventsFile(path string, w io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	st := NewShardState()
	if err := st.ReadEventsStrict(f); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, strings.Join(Normalize(st.Results(nil)), "\n"))
	return err
}
