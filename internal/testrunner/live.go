package testrunner

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

const maxFailureSummary = 5

type liveKey struct{ tester, id int }

type liveTest struct {
	file, name string
	done       bool
	skipped    bool
	failed     bool
	errs       []TestError
	shown      bool
}

type failKey struct{ file, name string }

// liveReporter prints package:test's compact reporter from the merged events
// of every tester: the progress line `MM:SS +passed ~skipped -failed: <test>`,
// one block per failure, and the closing line.
type liveReporter struct {
	mu    sync.Mutex
	w     io.Writer
	tty   bool
	width int

	started bool
	start   time.Time
	quit    chan struct{}

	suites map[liveKey]string
	tests  map[liveKey]*liveTest
	active []liveKey

	passed, skipped, failed int

	lastSet                 bool
	lastPassed, lastSkipped int
	lastFailed              int
	lastMsg, lastSuffix     string
	lastElapsed             int
	lastTruncated           bool
	newline                 bool
	shown                   map[failKey]bool
}

func newLiveReporter(w io.Writer) *liveReporter {
	l := &liveReporter{
		w: w, newline: true,
		suites: map[liveKey]string{}, tests: map[liveKey]*liveTest{}, shown: map[failKey]bool{},
	}
	if f, ok := w.(*os.File); ok && isTTY(w) {
		l.tty = true
		l.width = termWidth(f)
	}
	return l
}

func termWidth(f *os.File) int {
	var ws struct{ Row, Col, X, Y uint16 }
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws)))
	if e != 0 {
		return 0
	}
	return int(ws.Col)
}

// Feed folds one JSON event line from a tester.
func (l *liveReporter) Feed(tester int, line []byte) {
	var e rawEvent
	if json.Unmarshal(line, &e) != nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	switch e.Type {
	case "suite":
		if e.Suite != nil {
			l.suites[liveKey{tester, e.Suite.ID}] = e.Suite.Path
		}
	case "testStart":
		if e.Test == nil {
			return
		}
		k := liveKey{tester, e.Test.ID}
		if l.tests[k] != nil {
			return
		}
		lt := &liveTest{file: l.suites[liveKey{tester, e.Test.SuiteID}], name: e.Test.Name}
		l.tests[k] = lt
		first := !l.started
		if first {
			l.begin()
		}
		l.active = append(l.active, k)
		if len(l.active) == 1 {
			l.progress(lt.description(), true, "")
		}
	case "print":
		if lt := l.tests[liveKey{tester, e.TestID}]; lt != nil && !lt.skipped {
			l.progress(lt.description(), false, "")
			l.breakLine()
			if e.MessageType == "skip" {
				fmt.Fprintln(l.w, indent(e.Message))
			} else {
				fmt.Fprintln(l.w, e.Message)
			}
		}
	case "error":
		lt := l.tests[liveKey{tester, e.TestID}]
		if lt == nil {
			return
		}
		lt.errs = append(lt.errs, TestError{Message: e.Error, Stack: e.StackTrace, Failure: e.IsFailure})
		if lt.done {
			if !lt.failed {
				lt.failed = true
				l.failed++
				if !lt.skipped {
					l.passed--
				}
			}
			l.showFailure(lt)
		}
	case "testDone":
		k := liveKey{tester, e.TestID}
		lt := l.tests[k]
		if lt == nil || lt.done {
			return
		}
		lt.done = true
		lt.skipped = e.Skipped
		for i, a := range l.active {
			if a == k {
				l.active = append(l.active[:i], l.active[i+1:]...)
				break
			}
		}
		switch {
		case e.Result != "success" || len(lt.errs) > 0:
			lt.failed = true
			l.failed++
			l.showFailure(lt)
		case e.Hidden:
			l.progress(l.oldest(lt), true, "")
		case e.Skipped:
			l.skipped++
			l.progress(l.oldest(lt), true, "")
		default:
			l.passed++
			l.progress(l.oldest(lt), true, "")
		}
	}
}

func (lt *liveTest) description() string {
	if lt.file == "" || lt.name == "loading "+lt.file {
		return lt.name
	}
	return lt.file + ": " + lt.name
}

func (l *liveReporter) oldest(done *liveTest) string {
	if len(l.active) > 0 {
		return l.tests[l.active[0]].description()
	}
	return done.description()
}

func (l *liveReporter) begin() {
	l.started = true
	l.start = time.Now()
	if !l.tty {
		return
	}
	l.quit = make(chan struct{})
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-l.quit:
				return
			case <-t.C:
				l.mu.Lock()
				l.progress(l.lastMsg, true, "")
				l.mu.Unlock()
			}
		}
	}()
}

func (l *liveReporter) showFailure(lt *liveTest) {
	l.shown[failKey{lt.file, lt.name}] = true
	l.progress(lt.description(), false, " "+l.paint("1;31", "[E]"))
	l.breakLine()
	for _, e := range lt.errs {
		fmt.Fprintln(l.w, indent(e.Message))
		fmt.Fprintln(l.w, indent(e.Stack))
	}
}

func (l *liveReporter) paint(code, s string) string {
	if !l.tty || os.Getenv("NO_COLOR") != "" {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (l *liveReporter) breakLine() {
	if !l.newline {
		fmt.Fprintln(l.w)
	}
	l.newline = true
}

func (l *liveReporter) elapsed() time.Duration {
	if !l.started {
		return 0
	}
	return time.Since(l.start)
}

// progress prints the status line unless nothing changed since the last one.
func (l *liveReporter) progress(msg string, truncate bool, suffix string) {
	elapsed := int(l.elapsed().Seconds())
	if l.lastSet && l.passed == l.lastPassed && l.skipped == l.lastSkipped && l.failed == l.lastFailed &&
		msg == l.lastMsg && (suffix == "" || suffix == l.lastSuffix) && (truncate || !l.lastTruncated) &&
		(l.newline || elapsed == l.lastElapsed) {
		return
	}
	l.lastSet = true
	l.lastPassed, l.lastSkipped, l.lastFailed = l.passed, l.skipped, l.failed
	l.lastMsg, l.lastSuffix, l.lastElapsed, l.lastTruncated = msg, suffix, elapsed, truncate

	d := l.elapsed()
	var head strings.Builder
	fmt.Fprintf(&head, "%02d:%02d ", int(d.Minutes()), int(d.Seconds())%60)
	plain := head.Len()
	head.WriteString(l.paint("32", fmt.Sprintf("+%d", l.passed)))
	plain += len(fmt.Sprintf("+%d", l.passed))
	if l.skipped > 0 {
		s := fmt.Sprintf(" ~%d", l.skipped)
		head.WriteString(l.paint("33", s))
		plain += len(s)
	}
	if l.failed > 0 {
		s := fmt.Sprintf(" -%d", l.failed)
		head.WriteString(l.paint("31", s))
		plain += len(s)
	}
	head.WriteString(": ")
	plain += 2
	if truncate && l.width > 0 {
		msg = truncateText(msg, l.width-plain)
	}
	line := head.String() + msg + suffix
	if l.tty {
		pad := l.width - plain - utf8.RuneCountInString(msg) - utf8.RuneCountInString(stripANSI(suffix))
		fmt.Fprint(l.w, "\r"+line+strings.Repeat(" ", max(pad, 0)))
		l.newline = false
		return
	}
	fmt.Fprintln(l.w, line)
	l.newline = true
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// truncateText fits text in max columns the way package:test does: first and
// last words when they fit, else the tail.
func truncateText(text string, max int) string {
	r := []rune(text)
	if len(r) <= max || max < 8 {
		return text
	}
	words := strings.Split(text, " ")
	if len(words) > 1 {
		i := len(words)
		length := utf8.RuneCountInString(words[0]) + 4
		for {
			i--
			length += 1 + utf8.RuneCountInString(words[i])
			if length > max || i <= 0 {
				break
			}
		}
		if length > max || i == 0 {
			i++
		}
		if i < len(words)-4 {
			return words[0] + " ..." + " " + strings.Join(words[i:], " ")
		}
	}
	result := string(r[len(r)-max+4:])
	if first := strings.IndexByte(result, ' '); first > 0 {
		result = result[first:]
	}
	return "..." + result
}

// Finish prints what the run's results say the live events could not: failures
// from testers that died, then the closing line and the failing-test summary.
func (l *liveReporter) Finish(rep *Report) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.quit != nil {
		close(l.quit)
		l.quit = nil
	}
	l.passed, l.skipped, l.failed = 0, 0, 0
	var failures []TestResult
	for _, t := range rep.Results {
		switch {
		case t.Failed():
			l.failed++
			failures = append(failures, t)
		case t.Hidden:
		case t.Skipped:
			l.skipped++
		default:
			l.passed++
		}
	}
	if !l.started {
		l.begin()
	}
	for _, t := range failures {
		if l.shown[failKey{t.File, t.Name}] {
			continue
		}
		lt := &liveTest{file: t.File, name: t.Name, errs: t.Errors}
		l.showFailure(lt)
	}
	l.lastSet = false
	switch {
	case l.passed+l.skipped+l.failed == 0:
		if !l.newline {
			fmt.Fprint(l.w, "\r")
		}
		fmt.Fprintln(l.w, "No tests ran.")
		l.newline = true
		return
	case l.failed > 0 || !rep.OK():
		l.progress("Some tests failed.", true, "")
		l.breakLine()
		writeFailureSummary(l.w, failures)
	case l.passed == 0:
		l.progress("All tests skipped.", true, "")
		l.breakLine()
	case l.skipped == 0:
		l.progress("All tests passed!", true, "")
		l.breakLine()
	default:
		l.progress(fmt.Sprintf("%d skipped %s.", l.skipped, plural("test", l.skipped)), true, "")
		l.breakLine()
		l.lastSet = false
		l.progress("All other tests passed!", true, "")
		l.breakLine()
	}
}

func plural(noun string, n int) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

func writeFailureSummary(w io.Writer, failures []TestResult) {
	if len(failures) == 0 {
		return
	}
	sorted := append([]TestResult(nil), failures...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].File != sorted[j].File {
			return sorted[i].File < sorted[j].File
		}
		return sorted[i].Name < sorted[j].Name
	})
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Failing tests:")
	show := len(sorted)
	if show > maxFailureSummary {
		show = maxFailureSummary - 1
	}
	for _, t := range sorted[:show] {
		if t.File != "" {
			fmt.Fprintf(w, "  %s: %s\n", t.File, t.Name)
		} else {
			fmt.Fprintf(w, "  %s\n", t.Name)
		}
	}
	if rest := len(sorted) - show; rest > 0 {
		fmt.Fprintf(w, "  ... and %d more\n", rest)
	}
}

// WriteNotes prints what happened behind the scenes that package:test would
// not say: reruns after a crashed tester and, when asked, timings.
func (rep *Report) WriteNotes(w io.Writer, verbose bool) {
	for _, n := range rep.Reruns {
		if len(n.Files) == 0 {
			fmt.Fprintf(w, "dartgo test: %s\n", n.Reason)
			continue
		}
		fmt.Fprintf(w, "dartgo test: %s; reran %d file(s) one per process:\n", n.Reason, len(n.Files))
		for _, f := range n.Files {
			fmt.Fprintf(w, "  %s\n", f)
		}
	}
	if verbose || rep.Crashed > 0 {
		fmt.Fprintf(w, "dartgo test: %d files, %d tester processes started; compile %.1fs, run %.1fs", rep.Files, rep.Testers,
			rep.Compile.Seconds(), rep.Run.Seconds())
		if rep.Crashed > 0 {
			fmt.Fprintf(w, "; %d tester(s) crashed or hung", rep.Crashed)
		}
		fmt.Fprintln(w)
	}
}
