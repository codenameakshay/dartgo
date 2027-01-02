package testrunner

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// ghGroup is the `::group::` GithubReporter has open
// (test_core 0.6.20 lib/src/runner/reporter/github.dart).
type ghGroup int

const (
	ghUngrouped ghGroup = iota
	ghPassing
	ghSkipped
)

func ghStartGroup(title string) string {
	return "::group::" + strings.ReplaceAll(title, "\n", " ")
}

func (l *liveReporter) ghEndGroup() {
	if l.ghGroup != ghUngrouped {
		fmt.Fprintln(l.w, "::endgroup::")
		l.ghGroup = ghUngrouped
	}
}

func (l *liveReporter) ghName(lt *liveTest) string {
	if !lt.loading && l.printPath && lt.file != "" {
		return lt.file + ": " + lt.name
	}
	return lt.name
}

// ghComplete is GithubReporter._onComplete, plus the pass/skip/fail counts the
// engine keeps for the closing line.
func (l *liveReporter) ghComplete(lt *liveTest, hidden bool, result string) {
	failed := len(lt.errs) > 0
	switch {
	case result != "success":
		lt.failed = true
		l.failed++
		l.shown[failKey{lt.file, lt.name}] = true
	case hidden:
	case lt.skipped:
		l.skipped++
	default:
		l.passed++
	}
	if lt.synthetic && !failed && len(lt.msgs) == 0 {
		return
	}
	prefix, suffix := "✅", ""
	if failed {
		prefix, suffix = "❌", " (failed)"
	} else if lt.skipped {
		// test_core 0.6.18 (Flutter 3.47 / Dart 3.13) changed skipped icon and added groups.
		if sdkver.Before(3, 13, 0) {
			prefix, suffix = "❎", " (skipped)"
		} else {
			prefix, suffix = "⏭️", " (skipped)"
		}
	}
	line := prefix + " " + l.ghName(lt) + suffix
	if sdkver.Before(3, 13, 0) {
		if len(lt.msgs) == 0 && !failed {
			fmt.Fprintln(l.w, line)
		} else {
			fmt.Fprintln(l.w, ghStartGroup(line))
			for _, m := range lt.msgs {
				fmt.Fprintln(l.w, m)
			}
			for _, e := range lt.errs {
				fmt.Fprintln(l.w, e.Message)
				fmt.Fprintln(l.w, trimRight(e.Stack))
			}
			fmt.Fprintln(l.w, "::endgroup::")
		}
		lt.msgs = nil
		return
	}
	switch {
	case lt.skipped:
		if l.ghGroup == ghPassing {
			fmt.Fprintln(l.w, "::endgroup::")
		}
		if l.ghGroup != ghSkipped {
			fmt.Fprintln(l.w, ghStartGroup("⏭️ Skipped tests"))
			l.ghGroup = ghSkipped
		}
		fmt.Fprintln(l.w, line)
		for _, m := range lt.msgs {
			fmt.Fprintln(l.w, m)
		}
	case !failed && (len(lt.msgs) == 0 || !sdkver.Before(3, 14, 0)):
		// test_core 0.6.20 (Flutter 3.50 / Dart 3.14) keeps passing tests with output in the passing group.
		if l.ghGroup == ghSkipped {
			fmt.Fprintln(l.w, "::endgroup::")
		}
		if l.ghGroup != ghPassing {
			fmt.Fprintln(l.w, ghStartGroup("✅ Passing tests"))
			l.ghGroup = ghPassing
		}
		fmt.Fprintln(l.w, line)
		for _, m := range lt.msgs {
			fmt.Fprintln(l.w, m)
		}
	default:
		l.ghEndGroup()
		fmt.Fprintln(l.w, ghStartGroup(line))
		for _, m := range lt.msgs {
			fmt.Fprintln(l.w, m)
		}
		for _, e := range lt.errs {
			fmt.Fprintln(l.w, e.Message)
			fmt.Fprintln(l.w, trimRight(e.Stack))
		}
		fmt.Fprintln(l.w, "::endgroup::")
	}
	lt.msgs = nil
}

// ghAfterCompletion is GithubReporter._onError for a test that already completed.
func (l *liveReporter) ghAfterCompletion(lt *liveTest, e TestError) {
	l.shown[failKey{lt.file, lt.name}] = true
	l.ghEndGroup()
	fmt.Fprintln(l.w, ghStartGroup("❌ "+l.ghName(lt)+" (failed after test completion)"))
	fmt.Fprintln(l.w, e.Message)
	fmt.Fprintln(l.w, trimRight(e.Stack))
	fmt.Fprintln(l.w, "::endgroup::")
}

// ghFinish reports failures the live events missed (a tester that died), then
// GithubReporter._onDone's closing line.
func (l *liveReporter) ghFinish(failures []TestResult) {
	for _, t := range failures {
		if l.shown[failKey{t.File, t.Name}] {
			continue
		}
		lt := &liveTest{file: t.File, name: t.Name, loading: t.Name == "loading "+t.File, errs: t.Errors}
		l.ghEndGroup()
		fmt.Fprintln(l.w, ghStartGroup("❌ "+l.ghName(lt)+" (failed)"))
		for _, m := range t.Prints {
			fmt.Fprintln(l.w, m)
		}
		for _, e := range lt.errs {
			fmt.Fprintln(l.w, e.Message)
			fmt.Fprintln(l.w, trimRight(e.Stack))
		}
		fmt.Fprintln(l.w, "::endgroup::")
	}
	l.ghEndGroup()
	fmt.Fprintln(l.w)
	msg := fmt.Sprintf("%d %s passed", l.passed, plural("test", l.passed))
	if l.failed > 0 {
		msg += fmt.Sprintf(", %d failed", l.failed)
	}
	if l.skipped > 0 {
		msg += fmt.Sprintf(", %d skipped", l.skipped)
	}
	msg += "."
	if l.failed > 0 {
		fmt.Fprintln(l.w, "::error::"+msg)
	} else {
		fmt.Fprintln(l.w, "🎉 "+msg)
	}
}

// trimRight is Dart's String.trimRight.
func trimRight(s string) string {
	return strings.TrimRightFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
}
