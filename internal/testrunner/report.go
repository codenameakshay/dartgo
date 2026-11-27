package testrunner

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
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
					fmt.Fprintf(r.opts.Err, "\r\033[K")
				}
				return
			case <-t.C:
				if tty {
					fmt.Fprintf(r.opts.Err, "\r\033[K%s", line())
				} else {
					fmt.Fprintln(r.opts.Err, line())
				}
			}
		}
	}()
	return func() { close(quit); <-done }
}

func fmtDur(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

func clip(s string, lines int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > lines {
		ls = append(ls[:lines], fmt.Sprintf("... %d more lines", len(ls)-lines))
	}
	return strings.Join(ls, "\n")
}

// Summarize prints failures, notes and the totals line.
func (rep *Report) Summarize(w io.Writer) {
	var passed, failed, skipped, failedHidden int
	for _, t := range rep.Results {
		switch {
		case t.Failed() && t.Hidden:
			failedHidden++
		case t.Failed():
			failed++
		case t.Hidden:
		case t.Skipped:
			skipped++
		default:
			passed++
		}
	}
	for _, t := range rep.Results {
		if !t.Failed() {
			continue
		}
		fmt.Fprintf(w, "\nFAILED %s\n  %s\n", t.File, t.Name)
		for _, e := range t.Errors {
			fmt.Fprintf(w, "%s\n", indent(clip(e.Message, 30)))
			if e.Stack != "" {
				fmt.Fprintf(w, "%s\n", indent(clip(e.Stack, 12)))
			}
		}
		if len(t.Prints) > 0 {
			fmt.Fprintf(w, "  output:\n%s\n", indent(clip(strings.Join(t.Prints, "\n"), 20)))
		}
	}
	for _, n := range rep.Reruns {
		if len(n.Files) == 0 {
			fmt.Fprintf(w, "\nNOTE: %s\n", n.Reason)
			continue
		}
		fmt.Fprintf(w, "\nNOTE: %s; reran %d file(s) one per process:\n", n.Reason, len(n.Files))
		for _, f := range n.Files {
			fmt.Fprintf(w, "  %s\n", f)
		}
	}
	fmt.Fprintf(w, "\n%d passed, %d skipped, %d failed", passed, skipped, failed+failedHidden)
	fmt.Fprintf(w, " in %d files (%d tester processes started; compile %.1fs, run %.1fs)", rep.Files, rep.Testers,
		rep.Compile.Seconds(), rep.Run.Seconds())
	if rep.Crashed > 0 {
		fmt.Fprintf(w, "; %d tester(s) crashed or hung", rep.Crashed)
	}
	if passed+skipped+failed+failedHidden == 0 {
		fmt.Fprintf(w, "\nNo tests ran.")
	}
	fmt.Fprintln(w)
}

func indent(s string) string { return "    " + strings.ReplaceAll(s, "\n", "\n    ") }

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
	if err := st.ReadEvents(f); err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, strings.Join(Normalize(st.Results(nil)), "\n"))
	return err
}
