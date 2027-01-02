package cli

import (
	"cmp"
	"fmt"
	"github.com/codenameakshay/dartgo/internal/proc"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/fixdata"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/pubspec"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// finalItem is flutter_tools' AnalysisError: one line of `flutter analyze`.
type finalItem struct {
	file          string
	line, column  int
	severity      diagnostic.Severity
	message, code string
	diag          *diagnostic.Diagnostic // nil for an item from the cache
}

// fragment is WrittenError.messageSentenceFragment.
func (e finalItem) fragment() string {
	message := e.message
	if !sdkver.Before(3, 12, 0) { // since Flutter 3.44
		message = strings.ReplaceAll(message, "\n", " ")
	}
	return strings.TrimSuffix(message, ".")
}

func severityLevel(s diagnostic.Severity) int {
	switch s {
	case diagnostic.SeverityError:
		return 0
	case diagnostic.SeverityWarning:
		return 1
	}
	return 2
}

// olderSDKError hands a run off because of an error that recoveryDiffers found.
type olderSDKError struct{ code string }

func (e *olderSDKError) Error() string {
	return fmt.Sprintf("the code has the error %s, which Dart %s can report differently", e.code, sdkver.String())
}

// recoveryDiffers returns an error in r's file after which the target SDK, when it is older
// than the one dartgo is ported from, can report something else than dartgo does. Only code
// that does not compile has one.
func recoveryDiffers(r *diagsFile) string {
	if !sdkver.Before(3, 14, 0) {
		return ""
	}
	if r.recoveryError != "" {
		return r.recoveryError
	}
	return recoveryDiffersIn(r.diagnostics)
}

func recoveryDiffersIn(ds []*diagnostic.Diagnostic) string {
	if !sdkver.Before(3, 14, 0) {
		return ""
	}
	for _, d := range ds {
		if d.Code.Severity() == diagnostic.SeverityError && !d.Code.SameInOlderSDKs() {
			return strings.ToLower(d.Code.Name)
		}
	}
	return ""
}

// finalItems applies the analysis options' `errors:` processors to a file's
// diagnostics and drops TODOs and ignored codes, as the oracle's runFinal does.
func finalItems(r *diagsFile, rel string) []finalItem {
	var out []finalItem
	for _, d := range r.diagnostics {
		if d.Code.Type == diagnostic.TypeTodo {
			continue
		}
		severity := d.Code.Severity()
		name := strings.ToLower(d.Code.Name)
		if r.options != nil {
			if i := slices.IndexFunc(r.options.ErrorProcessors, func(p project.ErrorProc) bool { return p.Code == name }); i >= 0 {
				switch r.options.ErrorProcessors[i].Severity {
				case "":
					continue
				case "error":
					severity = diagnostic.SeverityError
				case "warning":
					severity = diagnostic.SeverityWarning
				case "info":
					severity = diagnostic.SeverityInfo
				}
			}
		}
		line, column := lineColumn(r.lineStarts, d.Offset)
		// The analysis server's LSP message: the message, then the correction on its own line.
		message := d.Message
		// Flutter before 3.44 used the server's older protocol, which sends it apart.
		if d.Correction != "" && !sdkver.Before(3, 12, 0) {
			message += "\n" + d.Correction
		}
		out = append(out, finalItem{rel, line, column, severity, message, name, d})
	}
	return out
}

func yamlFinalItems(dr diagsRoot, rel func(string) string) []finalItem {
	var out []finalItem
	session := project.NewOptionsSession()
	for _, path := range dr.yaml {
		r := &diagsFile{path: path}
		switch filepath.Base(path) {
		case "analysis_options.yaml":
			r.options, r.lineStarts, r.diagnostics = session.Diagnose(dr.ctx.SF, dr.cr.Root, path)
		case "pubspec.yaml":
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			content := string(data)
			r.options = dr.ctx.OptionsFor(path)
			r.diagnostics = pubspec.ValidateWithLints(path, content, r.options.LintRules)
			if len(r.diagnostics) != 0 {
				r.lineStarts = project.YAMLLineStarts(strings.TrimPrefix(content, "\ufeff"))
			}
		}
		out = append(out, finalItems(r, rel(path))...)
	}
	pkgName := filepath.Base(dr.cr.Root)
	for _, path := range dr.fixData {
		data, err := os.ReadFile(path)
		if err != nil || !utf8.Valid(data) {
			continue
		}
		content := string(data)
		r := &diagsFile{
			path:        path,
			options:     dr.ctx.OptionsFor(path),
			diagnostics: fixdata.Validate(content, pkgName),
		}
		if len(r.diagnostics) != 0 {
			r.lineStarts = project.YAMLLineStarts(strings.TrimPrefix(content, "\ufeff"))
		}
		out = append(out, finalItems(r, rel(path))...)
	}
	return out
}

// lineColumn is LineInfo.getLocation.
func lineColumn(starts []int, offset int) (int, int) {
	i, found := slices.BinarySearch(starts, offset)
	if !found {
		i--
	}
	if i < 0 {
		return 1, offset + 1
	}
	return i + 1, offset - starts[i] + 1
}

// sortFinal is flutter_tools' AnalysisError.compareTo.
func sortFinal(items []finalItem) {
	slices.SortStableFunc(items, func(a, b finalItem) int {
		return cmp.Or(project.CompareDartStrings(a.file, b.file), cmp.Compare(a.line, b.line), cmp.Compare(a.column, b.column),
			cmp.Compare(severityLevel(b.severity), severityLevel(a.severity)), project.CompareDartStrings(a.message, b.message))
	})
}

// finalLine is flutter_tools' AnalysisError.toString without colors or wrapping.
func finalLine(e finalItem) string {
	name := map[diagnostic.Severity]string{diagnostic.SeverityError: "error", diagnostic.SeverityWarning: "warning"}[e.severity]
	if name == "" {
		name = "info"
	}
	sep := " • "
	if proc.Windows {
		sep = " - "
	}
	return strings.Repeat(" ", 7-len(name)) + name + sep + e.fragment() + sep + e.file + ":" + strconv.Itoa(e.line) + ":" + strconv.Itoa(e.column) + sep + e.code + "\n"
}

func writeFinal(w io.Writer, items []finalItem) error {
	sortFinal(items)
	var b strings.Builder
	for _, e := range items {
		b.WriteString(finalLine(e))
	}
	switch len(items) {
	case 0:
		b.WriteString("No issues found!\n")
	case 1:
		b.WriteString("\n1 issue found.\n")
	default:
		b.WriteString("\n" + strconv.Itoa(len(items)) + " issues found.\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}
