package cli

import (
	"cmp"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// runDartAnalyze is `dart analyze`, for a machine without Flutter: the same analysis as
// `flutter analyze`, printed as commands/analyze.dart of dartdev does.
// ponytail: it uses none of the caches, which hold what flutter analyze prints.
func runDartAnalyze(dart string, args []string, stdout, stderr io.Writer) int {
	handOff := func(reason string) int {
		fmt.Fprintf(stderr, "dartgo analyze: handing off to dart analyze: %s\n", strings.ReplaceAll(reason, "\n", " "))
		return execFlutter(dart, append([]string{dart, "analyze"}, args...))
	}
	fatalInfos, fatalWarnings := false, true
	var paths []string
	for _, a := range args {
		switch {
		case a == "--fatal-infos":
			fatalInfos = true
		case a == "--fatal-warnings":
			fatalWarnings = true
		case a == "--no-fatal-warnings":
			fatalWarnings = false
		case strings.HasPrefix(a, "-"):
			return handOff("option " + a + " is not reproduced")
		default:
			paths = append(paths, a)
		}
	}
	real, err := filepath.EvalSymlinks(dart)
	if err != nil {
		return handOff(err.Error())
	}
	sdk := filepath.Dir(filepath.Dir(real))
	if !project.IsFile(filepath.Join(sdk, "lib", "core", "core.dart")) {
		return handOff("the Dart SDK of " + dart + " was not found")
	}
	if !formatcli.UseSDKAt(sdk) {
		return handOff("the Dart SDK is not " + formatcli.SupportedSDKs())
	}
	cwd, err := os.Getwd()
	if err == nil {
		cwd, err = filepath.EvalSymlinks(cwd)
	}
	if err != nil {
		return handOff(err.Error())
	}
	targets, names, from := []string{cwd}, []string{filepath.Base(cwd)}, cwd
	if len(paths) > 0 {
		targets, names = nil, nil
		var singleOrig string
		var singleIsDir bool
		for _, p := range paths {
			if p == "" {
				return handOff("path does not exist")
			}
			orig := project.JoinPath(cwd, p)
			st, err := os.Stat(orig)
			if err != nil {
				return handOff("path does not exist")
			}
			target, err := filepath.EvalSymlinks(orig)
			if err != nil {
				return handOff(err.Error())
			}
			if !slices.Contains(targets, target) {
				targets = append(targets, target)
			}
			names = append(names, filepath.Base(p))
			singleOrig, singleIsDir = orig, st.IsDir()
		}
		if len(paths) == 1 {
			if singleIsDir {
				from = targets[0]
			} else if from, err = filepath.EvalSymlinks(filepath.Dir(singleOrig)); err != nil {
				return handOff(err.Error())
			}
		}
	}

	out := newDartOutput(stdout)
	done := out.progress("Analyzing " + strings.Join(names, ", "))
	items, err := collectAnalyzeLocal(targets, sdk, true, nil, nil)
	if err != nil {
		return handOff(err.Error())
	}
	items, _ = splitCustomLint(items)
	for _, e := range items {
		// dart analyze explains some errors (and incompatible_lint) with more lines, which the port does not compute.
		if e.diag == nil || e.diag.Code.Severity() == diagnostic.SeverityError || len(e.diag.ContextMessages) > 0 || e.code == "incompatible_lint" {
			return handOff("the code has the error " + e.code)
		}
	}
	done()
	if len(items) == 0 {
		fmt.Fprintln(stdout, "No issues found!")
		return 0
	}
	// Errors in the two options files come first: they can be the cause of other errors.
	sort.SliceStable(items, func(i, j int) bool { return compareDartItems(items[i], items[j]) < 0 })
	priority := func(e finalItem) bool {
		name := filepath.Base(e.file)
		return e.severity == diagnostic.SeverityError && (name == "pubspec.yaml" || name == "analysis_options.yaml")
	}
	var b strings.Builder
	var first, rest []finalItem
	for _, e := range items {
		if priority(e) {
			first = append(first, e)
		} else {
			rest = append(rest, e)
		}
	}
	if len(first) > 0 {
		b.WriteString("\nErrors were found in 'pubspec.yaml' and/or 'analysis_options.yaml' which might result in either invalid diagnostics being produced or valid diagnostics being missed.\n")
		out.items(&b, first, from)
		if len(rest) > 0 {
			b.WriteString("Errors in remaining files.\n")
		}
	}
	if len(rest) > 0 {
		out.items(&b, rest, from)
	}
	noun := "issues"
	if len(items) == 1 {
		noun = "issue"
	}
	fmt.Fprintf(&b, "%d %s found.\n", len(items), noun)
	io.WriteString(stdout, b.String())
	has := func(s diagnostic.Severity) bool {
		return slices.ContainsFunc(items, func(e finalItem) bool { return e.severity == s })
	}
	switch {
	case has(diagnostic.SeverityError):
		return 3
	case fatalWarnings && has(diagnostic.SeverityWarning):
		return 2
	case fatalInfos && has(diagnostic.SeverityInfo):
		return 1
	}
	return 0
}

func compareDartItems(a, b finalItem) int {
	am, bm := a.message, b.message
	if a.diag != nil {
		am = a.diag.Message
	}
	if b.diag != nil {
		bm = b.diag.Message
	}
	return cmp.Or(cmp.Compare(severityLevel(a.severity), severityLevel(b.severity)), project.CompareDartStrings(a.file, b.file),
		cmp.Compare(a.line, b.line), cmp.Compare(a.column, b.column), project.CompareDartStrings(am, bm))
}

// dartOutput prints like dartdev's logger.
type dartOutput struct {
	w       io.Writer
	ansi    bool
	columns int // 0 when the output is not a terminal
}

func newDartOutput(w io.Writer) dartOutput {
	o := dartOutput{w: w}
	if f, ok := w.(*os.File); ok {
		if columns, ok := proc.TermColumns(f); ok {
			o.columns, o.ansi = columns, proc.EnableANSI(f)
		}
	}
	return o
}

// progress prints the message, and the returned function completes its line. On a terminal,
// dartdev before Dart 3.14 puts the time behind it.
// ponytail: no animation in between; a run takes about a second.
func (o dartOutput) progress(message string) (done func()) {
	if !o.ansi || !sdkver.Before(3, 14, 0) {
		return func() { fmt.Fprintln(o.w, message+"...") }
	}
	start := time.Now()
	fmt.Fprintf(o.w, "%-40s", message+"...  ")
	return func() { fmt.Fprintf(o.w, "\b%.1fs\n", time.Since(start).Seconds()) }
}

const dartBodyIndent = "          " // the severity and the separator

// items is emitDefaultFormat.
func (o dartOutput) items(b *strings.Builder, items []finalItem, from string) {
	color := func(code, s string) string {
		if !o.ansi {
			return s
		}
		return code + s + "\x1b[0m"
	}
	bullet := "-"
	if o.ansi {
		bullet = "•"
	}
	b.WriteString("\n")
	for _, e := range items {
		severity := "info"
		switch e.severity {
		case diagnostic.SeverityError:
			severity = "error"
		case diagnostic.SeverityWarning:
			severity = "warning"
		}
		severity = strings.Repeat(" ", 7-len(severity)) + severity
		if e.severity == diagnostic.SeverityError {
			severity = color("\x1b[31m", severity)
		}
		message := color("\x1b[1m", e.diag.Message)
		if e.diag.Correction != "" {
			message += " " + e.diag.Correction
		}
		text := fmt.Sprintf("%s:%d:%d %s %s %s %s", dartRelative(from, e.file), e.line, e.column, bullet, message, bullet, color("\x1b[32m", e.code))
		if o.columns > 0 {
			text = wrapDartText(text, o.columns-len(dartBodyIndent))
		}
		b.WriteString(severity + " " + bullet + " " + strings.ReplaceAll(text, "\n", "\n"+dartBodyIndent) + "\n")

	}
	b.WriteString("\n")
}

// dartRelative is _relativePath: the shorter of the two forms.
func dartRelative(from, file string) string {
	if rel := shownPath(from, file); len(rel) <= len(file) {
		return rel
	}
	return file
}

// wrapDartText is wrapText of dartdev's utils.dart: it breaks at spaces and does not count
// ANSI codes.
func wrapDartText(text string, width int) string {
	runes := []rune(text)
	var visible []rune
	position := make([]int, 0, len(runes)) // of each visible rune in runes
	for i := 0; i < len(runes); i++ {
		if runes[i] == '\x1b' {
			for i < len(runes) && runes[i] != 'm' {
				i++
			}
			continue
		}
		visible = append(visible, runes[i])
		position = append(position, i)
	}
	for start, end := 0, width; end < len(visible) && end > 0; end = start + width {
		space := end
		for space >= 0 && visible[space] != ' ' {
			space--
		}
		if space <= start {
			next := slices.Index(visible[end:], ' ')
			if next < 0 {
				break
			}
			space = end + next
		}
		runes[position[space]] = '\n'
		start = space + 1
	}
	return string(runes)
}
