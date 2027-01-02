package testrunner

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

const maxFailureSummary = 5

type liveKey struct{ tester, id int }

type liveTest struct {
	file, name string
	done       bool
	hidden     bool
	skipped    bool
	skipPrints bool
	loading    bool
	failed     bool
	errs       []TestError
	shown      bool
	synthetic  bool
	msgs       []string // github: prints held until the test completes
}

type failKey struct{ file, name string }

// liveReporter prints package:test's compact reporter from the merged events
// of every tester: the progress line `MM:SS +passed ~skipped -failed: <test>`,
// one block per failure, and the closing line.
type liveReporter struct {
	mu        sync.Mutex
	w         io.Writer
	compact   bool
	github    bool
	ghGroup   ghGroup
	color     bool
	printPath bool
	dart      string
	width     int

	started bool
	start   time.Time
	quit    chan struct{}

	groups map[liveKey]string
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

func newLiveReporter(w io.Writer, reporter string, printPath bool, dart string, color *bool) *liveReporter {
	l := &liveReporter{
		w: w, newline: true, compact: reporter == "compact", github: reporter == "github", printPath: printPath, dart: dart,
		groups: map[liveKey]string{}, suites: map[liveKey]string{}, tests: map[liveKey]*liveTest{}, shown: map[failKey]bool{},
	}
	if color != nil {
		l.color = *color
	} else {
		// Flutter disables reporter colors when stdout does not support ANSI.
		// package:test can still select compact output when FORCE_COLOR is set.
		l.color = isTTY(w) && useTerminalColors(w)
	}
	if l.github {
		l.color = false
		// GithubReporter's spacer between pre-test output and the results.
		fmt.Fprintln(l.w)
	}
	if f, ok := w.(*os.File); ok && isTTY(w) {
		l.width = termWidth(f)
	}
	if l.width == 0 {
		l.width = 200
	}
	return l
}

// DefaultReporter follows package:test's default for the output destination.
func DefaultReporter(w io.Writer) string {
	switch {
	case os.Getenv("_DART_TEST_TESTING") == "true":
		return "expanded"
	case os.Getenv("GITHUB_ACTIONS") == "true":
		return "github"
	case useTerminalColors(w):
		return "compact"
	default:
		return "expanded"
	}
}

func useTerminalColors(w io.Writer) bool {
	if !sdkver.Before(3, 13, 0) {
		// test_core 0.6.18 (Flutter 3.47 / Dart 3.13) added color env var checks.
		if _, disabled := os.LookupEnv("NO_COLOR"); disabled || os.Getenv("TERM") == "dumb" || os.Getenv("CLICOLOR") == "0" {
			return false
		}
		for _, flag := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
			if _, enabled := os.LookupEnv(flag); enabled {
				return true
			}
		}
	}
	return isTTY(w) && os.Getenv("_DART_TEST_TESTING") != "true"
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
	case "group":
		if l.github && e.Group != nil {
			l.groups[liveKey{tester, e.Group.ID}] = e.Group.Name
		}
	case "testStart":
		if e.Test == nil {
			return
		}
		k := liveKey{tester, e.Test.ID}
		if l.tests[k] != nil {
			return
		}
		lt := &liveTest{file: l.suites[liveKey{tester, e.Test.SuiteID}], name: e.Test.Name, skipPrints: e.Test.Metadata.Skip}
		lt.loading = len(e.Test.GroupIDs) == 0 && lt.name == "loading "+lt.file
		if l.github {
			individualName := lt.name
			if ids := e.Test.GroupIDs; len(ids) > 0 {
				if group := l.groups[liveKey{tester, ids[len(ids)-1]}]; group != "" {
					individualName = strings.TrimPrefix(individualName, group+" ")
				}
			}
			lt.synthetic = lt.loading || individualName == "(setUpAll)" || individualName == "(tearDownAll)"
		}
		l.tests[k] = lt
		first := !l.started
		if first {
			l.begin()
		}
		l.active = append(l.active, k)
		if l.github {
			return
		}
		if len(l.active) == 1 || !lt.loading && !l.hasActiveTest(k) {
			l.progress(l.description(lt), true, "")
		}
	case "print":
		if lt := l.tests[liveKey{tester, e.TestID}]; lt != nil && l.github {
			if lt.done {
				l.ghEndGroup()
				fmt.Fprintln(l.w, e.Message)
			} else {
				lt.msgs = append(lt.msgs, e.Message)
			}
		} else if lt != nil && (!l.compact || !lt.skipPrints) {
			l.progress(l.description(lt), !l.compact, "")
			l.breakLine()
			if e.MessageType == "skip" && !l.compact {
				fmt.Fprintln(l.w, "  "+l.paint("33", e.Message))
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
				if !lt.skipped && !lt.hidden {
					l.passed--
				}
			}
			if l.github {
				l.ghAfterCompletion(lt, lt.errs[len(lt.errs)-1])
				return
			}
			l.showFailure(lt, lt.errs[len(lt.errs)-1:])
		}
	case "testDone":
		k := liveKey{tester, e.TestID}
		lt := l.tests[k]
		if lt == nil || lt.done {
			return
		}
		lt.done = true
		lt.hidden = e.Hidden
		lt.skipped = e.Skipped
		for i, a := range l.active {
			if a == k {
				l.active = append(l.active[:i], l.active[i+1:]...)
				break
			}
		}
		switch {
		case l.github:
			l.ghComplete(lt, e.Hidden, e.Result)
			return
		case e.Result != "success" || len(lt.errs) > 0:
			lt.failed = true
			l.failed++
			l.showFailure(lt, lt.errs)
			if l.compact && l.dart != "" {
				fmt.Fprintf(l.w, "\n%s %s test %s -p vm --plain-name '%s'\n",
					l.paint("1;36", "To run this test again:"), l.dart, lt.file, strings.ReplaceAll(lt.name, "'", `'\''`))
			}
		case e.Hidden:
		case e.Skipped:
			l.skipped++
		default:
			l.passed++
		}
		if !lt.failed && !lt.loading {
			if next := l.oldest(lt); next != nil {
				l.progress(l.description(next), true, "")
			}
		}
	}
}

func (l *liveReporter) description(lt *liveTest) string {
	if lt.loading {
		return l.paint("1;90", lt.name)
	}
	if !l.printPath || lt.file == "" {
		return lt.name
	}
	return lt.file + ": " + lt.name
}

func (l *liveReporter) hasActiveTest(except liveKey) bool {
	for _, k := range l.active {
		if k != except && !l.tests[k].loading {
			return true
		}
	}
	return false
}

func (l *liveReporter) oldest(done *liveTest) *liveTest {
	for _, k := range l.active {
		if lt := l.tests[k]; !lt.loading {
			return lt
		}
	}
	if l.compact {
		return done
	}
	return nil
}

func (l *liveReporter) begin() {
	l.started = true
	l.start = time.Now()
	if !l.compact {
		return
	}
	l.quit = make(chan struct{})
	quit := l.quit
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-quit:
				return
			case <-t.C:
				l.mu.Lock()
				if l.quit == quit {
					l.progress(l.lastMsg, true, "")
				}
				l.mu.Unlock()
			}
		}
	}()
}

func (l *liveReporter) showFailure(lt *liveTest, errs []TestError) {
	l.shown[failKey{lt.file, lt.name}] = true
	for _, e := range errs {
		l.progress(l.description(lt), false, " "+l.paint("1;31", "[E]"))
		l.breakLine()
		fmt.Fprintln(l.w, indent(e.Message))
		if !lt.loading || e.Stack != "" {
			fmt.Fprintln(l.w, indent(e.Stack))
		}
	}
}

func (l *liveReporter) paint(code, s string) string {
	if !l.color {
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
		msg == l.lastMsg && (suffix == "" || suffix == l.lastSuffix) &&
		(!l.compact || (truncate || !l.lastTruncated) && (l.newline || elapsed == l.lastElapsed)) {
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
	if l.compact && truncate {
		msg = truncateText(msg, l.width-plain)
	}
	line := head.String() + msg + suffix
	if l.compact {
		pad := l.width - 1 - plain - utf8.RuneCountInString(stripANSI(msg+suffix))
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
	defer l.stopLocked()
	l.passed, l.skipped, l.failed = 0, 0, 0
	var failures []TestResult
	for _, t := range rep.Results {
		if l.github && t.skippedAtCompletion {
			l.skipped++
			if !t.errorAfterCompletion {
				continue
			}
		}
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
	if l.github {
		l.ghFinish(failures)
		return
	}
	if !l.started {
		l.begin()
	}
	for _, t := range failures {
		if l.shown[failKey{t.File, t.Name}] {
			continue
		}
		lt := &liveTest{file: t.File, name: t.Name, loading: t.Name == "loading "+t.File}
		l.showFailure(lt, t.Errors)
	}
	l.lastSet = false
	switch {
	case l.passed+l.skipped+l.failed == 0:
		if !l.newline {
			fmt.Fprint(l.w, "\rNo tests ran."+strings.Repeat(" ", max(l.width-len("No tests ran."), 0))+"\n")
		} else {
			fmt.Fprintln(l.w, "No tests ran.")
		}
		l.newline = true
		return
	case l.failed > 0 || !rep.OK():
		l.progress(l.paint("31", "Some tests failed."), true, "")
		l.breakLine()
		// test_core 0.6.17 (Flutter 3.44 / Dart 3.12) added the expanded failing-tests summary.
		if !l.compact && !sdkver.Before(3, 12, 0) {
			writeFailureSummary(l.w, failures)
		}
	case l.passed == 0:
		msg := "All tests skipped."
		if l.compact {
			msg = l.paint("33", msg)
		}
		l.progress(msg, true, "")
		l.breakLine()
	case l.skipped == 0 || !l.compact:
		l.progress("All tests passed!", true, "")
		l.breakLine()
	default:
		l.progress(l.paint("33", fmt.Sprintf("%d skipped %s.", l.skipped, plural("test", l.skipped))), true, "")
		l.breakLine()
		l.lastSet = false
		l.progress("All other tests passed!", true, "")
		l.breakLine()
	}
}

func (l *liveReporter) stopLocked() {
	if l.quit != nil {
		close(l.quit)
		l.quit = nil
	}
}

func (l *liveReporter) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stopLocked()
	l.breakLine()
}

func (e Env) dartBinary() string {
	return filepath.Join(e.FlutterRoot, "bin", "cache", "dart-sdk", "bin", "dart")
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
