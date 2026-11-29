package formatcli

import (
	"bufio"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

var (
	//go:embed help.txt
	helpText string
	//go:embed help_verbose.txt
	helpVerboseText string
)

// latestVersion is the newest language version (dart_version_history.dart).
var latestVersion = format.Version{Major: 3, Minor: 13}

type spec struct {
	name, abbr string
	flag       bool
	allowed    []string
}

var specs = []spec{
	{name: "help", abbr: "h", flag: true},
	{name: "verbose", abbr: "v", flag: true},
	{name: "output", abbr: "o", allowed: []string{"write", "show", "json", "none"}},
	{name: "show", allowed: []string{"all", "changed", "none"}},
	{name: "summary", allowed: []string{"line", "profile", "none"}},
	{name: "language-version"},
	{name: "set-exit-if-changed", flag: true},
	{name: "page-width"},
	{name: "line-length", abbr: "l"},
	{name: "trailing-commas"},
	{name: "indent", abbr: "i"},
	{name: "follow-links", flag: true},
	{name: "version", flag: true},
	{name: "enable-experiment"},
	{name: "selection"},
	{name: "stdin-name"},
}

type parsed struct {
	vals  map[string][]string
	flags map[string]bool
	rest  []string
}

func (p *parsed) was(name string) bool { return len(p.vals[name]) > 0 || p.flags[name] }
func (p *parsed) opt(name, def string) string {
	if v := p.vals[name]; len(v) > 0 {
		return v[len(v)-1]
	}
	return def
}

// parseArgs follows package:args: long options take `=value` or the next argument,
// short ones an attached value or the next argument, flags may be combined (`-hv`),
// options may follow paths and `--` ends option parsing. It returns an error message.
func parseArgs(args []string) (*parsed, string) {
	p := &parsed{vals: map[string][]string{}, flags: map[string]bool{}}
	find := func(f func(spec) bool) *spec {
		for i := range specs {
			if f(specs[i]) {
				return &specs[i]
			}
		}
		return nil
	}
	set := func(s *spec, display, v string) string {
		if s.allowed != nil && !slices.Contains(s.allowed, v) {
			return fmt.Sprintf("%q is not an allowed value for option %q.", v, display)
		}
		p.vals[s.name] = append(p.vals[s.name], v)
		return ""
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			p.rest = append(p.rest, args[i+1:]...)
			return p, ""
		case strings.HasPrefix(a, "--"):
			name, val, hasVal := strings.Cut(a[2:], "=")
			s := find(func(s spec) bool { return s.name == name })
			if s == nil {
				if base, ok := strings.CutPrefix(name, "no-"); ok {
					if positive := find(func(s spec) bool { return s.name == base }); positive != nil && positive.flag {
						return nil, fmt.Sprintf("Cannot negate option \"--%s\".", name)
					} else if positive != nil {
						return nil, fmt.Sprintf("Cannot negate non-flag option \"--%s\".", name)
					}
				}
				return nil, fmt.Sprintf("Could not find an option named \"--%s\".", name)
			}
			if s.flag {
				if hasVal {
					return nil, fmt.Sprintf("Flag option \"--%s\" should not be given a value.", name)
				}
				p.flags[name] = true
				continue
			}
			if !hasVal {
				if i+1 >= len(args) {
					return nil, fmt.Sprintf("Missing argument for \"--%s\".", name)
				}
				i++
				val = args[i]
			}
			if msg := set(s, "--"+name, val); msg != "" {
				return nil, msg
			}
		case len(a) > 1 && a[0] == '-':
			for j := 1; j < len(a); j++ {
				s := find(func(s spec) bool { return s.abbr == a[j:j+1] })
				if s == nil {
					if j == 1 {
						return nil, fmt.Sprintf("Could not find an option or flag \"-%c\".", a[j])
					}
					return nil, fmt.Sprintf("Could not find an option with short name \"-%c\".", a[j])
				}
				if s.flag {
					p.flags[s.name] = true
					continue
				}
				val := a[j+1:]
				if val == "" {
					if i+1 >= len(args) {
						return nil, fmt.Sprintf("Missing argument for \"-%s\".", s.abbr)
					}
					i++
					val = args[i]
				}
				if msg := set(s, "-"+s.abbr, val); msg != "" {
					return nil, msg
				}
				break
			}
		default:
			p.rest = append(p.rest, a)
		}
	}
	return p, ""
}

type options struct {
	langVersion  *format.Version
	indent       int
	pageWidth    int // 0 = unset
	commas       *format.TrailingCommas
	followLinks  bool
	show, output string
	summary      bool
	setExit      bool
	experiments  []string
}

var languageVersionPattern = regexp.MustCompile(`^([0-9]+)\.([0-9]+)$`)

// parseDartInt accepts decimal and 0x-prefixed integers, including the
// unsigned hexadecimal spellings of negative machine integers.
func parseDartInt(s string) (int, error) {
	s = strings.TrimFunc(s, func(r rune) bool { return r == '\ufeff' || unicode.IsSpace(r) })
	digits := s
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "+") {
		digits = s[1:]
	}
	if strings.HasPrefix(digits, "0x") || strings.HasPrefix(digits, "0X") {
		if strings.HasPrefix(s, "-") {
			n, err := strconv.ParseInt("-"+digits[2:], 16, strconv.IntSize)
			return int(n), err
		}
		n, err := strconv.ParseUint(digits[2:], 16, strconv.IntSize)
		return int(n), err
	}
	return strconv.Atoi(s)
}

type group struct{ failed bool }

type job struct {
	path, display string
	fo            format.Options
	grp           *group
	prev          *job // earlier job for the same file: wait until it has been written
	result        chan jobResult
	emitted       chan struct{}
}

type jobResult struct {
	out      string
	changed  bool
	snapshot *fileSnapshot
	err      error
}

// step is one thing to emit in order: a job's result, the end of a path argument (65
// if any of its files failed) or a message.
type step struct {
	j   *job
	grp *group
	msg string
}

type runner struct {
	out    *bufio.Writer
	stdout io.Writer
	errw   io.Writer
	args   []string
	dart   string
	o      options
	exit   int
	cache  *configCache
	files  int
	chgd   int
	// handoff is why the run goes to the real dart format ("" for no hand-off).
	handoff string
}

func (r *runner) errf(f string, a ...any) {
	r.out.Flush()
	fmt.Fprintf(r.errw, f, a...)
}

// handoffRun hands the whole run to dart format. stdin is what dart reads.
func (r *runner) handoffRun(reason string, stdin io.Reader) int {
	r.out.Flush()
	return handoff(r.dart, reason, r.args, stdin, r.stdout, r.errw)
}

// Run is `dartgo format`: it behaves like `dart format` (dart_style, see
// dart_style.pin), handing the run to the real dart format whenever it cannot
// guarantee the same output (see docs/format.md). It returns the process exit code.
func Run(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	if os.Getenv(dartChildEnv) == "1" {
		fmt.Fprintln(stderr, "dartgo: dart invoked dartgo format recursively")
		return 1
	}
	r := &runner{out: bufio.NewWriterSize(stdout, 1<<16), stdout: stdout, errw: stderr, args: args, dart: locateDart()}
	defer r.out.Flush()
	if reason := versionGuard(r.dart); reason != "" {
		return r.handoffRun(reason, stdin)
	}
	verbose := slices.Contains(args, "-v") || slices.Contains(args, "--verbose")
	usage := strings.TrimPrefix(helpText, "Idiomatically format Dart source code.\n\n")
	if verbose {
		usage = strings.TrimPrefix(helpVerboseText, "Idiomatically format Dart source code.\n\n")
	}
	usageErr := func(msg string) int {
		r.errf("%s\n\n%s", msg, usage)
		return 64
	}
	p, msg := parseArgs(args)
	if msg != "" {
		return usageErr(msg)
	}
	if p.flags["help"] {
		fmt.Fprint(r.out, "Idiomatically format Dart source code.\n\n"+usage)
		return 0
	}
	if p.flags["version"] {
		if p.flags["verbose"] {
			fmt.Fprintf(r.out, "dart_style %s supporting Dart language versions 2.12 through %d.%d\n", DartStyleVersion, latestVersion.Major, latestVersion.Minor)
		} else {
			fmt.Fprintln(r.out, DartStyleVersion)
		}
		return 0
	}
	o := &r.o
	o.show, o.output = p.opt("show", "changed"), p.opt("output", "write")
	summary := p.opt("summary", "line")
	if !p.was("output") && len(p.rest) == 0 {
		o.output = "show"
	}
	if !p.was("show") && (o.output == "show" || o.output == "json") {
		o.show = "none"
	}
	if !p.was("summary") && o.output == "json" {
		summary = "none"
	}
	if p.flags["verbose"] {
		return usageErr("Can only use --verbose with --help.")
	}
	if o.output == "json" && summary != "none" {
		return usageErr("Cannot print a summary with JSON output.")
	}
	o.summary = summary == "line"
	if p.was("language-version") {
		v := p.opt("language-version", "")
		if v == "latest" {
			o.langVersion = &latestVersion
		} else if m := languageVersionPattern.FindStringSubmatch(v); m != nil {
			if len(m[1]) > 18 || len(m[2]) > 18 {
				return r.handoffRun("language version too large", stdin)
			}
			ver, _ := parseVersion(v)
			o.langVersion = &ver
		} else {
			return usageErr(fmt.Sprintf("--language-version must be a version like \"3.2\" or \"latest\", was \"%s\".", v))
		}
	}
	pw := ""
	if p.was("page-width") {
		pw = p.opt("page-width", "")
	} else if p.was("line-length") {
		pw = p.opt("line-length", "")
	}
	if p.was("page-width") || p.was("line-length") {
		n, err := parseDartInt(pw)
		if err != nil {
			return usageErr(fmt.Sprintf("Page width must be an integer, was \"%s\".", pw))
		} else if n <= 0 {
			return usageErr(fmt.Sprintf("Page width must be a positive number, was %d.", n))
		}
		o.pageWidth = n
	}
	if p.was("trailing-commas") {
		switch v := p.opt("trailing-commas", ""); v {
		case "automate":
			c := format.TrailingCommasAutomate
			o.commas = &c
		case "preserve":
			c := format.TrailingCommasPreserve
			o.commas = &c
		default:
			return usageErr(fmt.Sprintf("--trailing-commas must be \"automate\" or \"preserve\", was \"%s\".", v))
		}
	}
	iv := p.opt("indent", "0")
	n, err := parseDartInt(iv)
	if err != nil {
		return usageErr(fmt.Sprintf("--indent must be an integer, was \"%s\".", iv))
	} else if n < 0 {
		return usageErr(fmt.Sprintf("--indent must be non-negative, was \"%s\".", iv))
	}
	o.indent = n
	var selection *[2]int
	if p.was("selection") {
		if len(p.rest) > 0 {
			return usageErr("Can only use --selection when reading from stdin.")
		}
		sel := p.opt("selection", "")
		bad := fmt.Sprintf("--selection must be a colon-separated pair of integers, was \"%s\".", sel)
		parts := strings.Split(sel, ":")
		if len(parts) != 2 {
			return usageErr(bad)
		}
		start, err1 := parseDartInt(parts[0])
		length, err2 := parseDartInt(parts[1])
		if err1 != nil || err2 != nil {
			return usageErr(bad)
		}
		selection = &[2]int{start, length}
	}
	o.followLinks, o.setExit = p.flags["follow-links"], p.flags["set-exit-if-changed"]
	for _, e := range p.vals["enable-experiment"] {
		o.experiments = append(o.experiments, strings.Split(e, ",")...)
	}
	if len(p.rest) == 0 {
		if isTerminal(stdin) {
			return usageErr("Missing paths to code to format.")
		}
		if o.output == "write" {
			return usageErr("Cannot use --output=write when reading from stdin.")
		}
	}
	if p.was("stdin-name") && len(p.rest) > 0 {
		return usageErr("Cannot pass --stdin-name when not reading from stdin.")
	}
	r.cache = newConfigCache(r.errf)
	start := time.Now()
	if len(p.rest) == 0 {
		r.formatStdin(stdin, p.opt("stdin-name", ""), p.was("stdin-name"), selection)
		return r.exit
	}
	if summary == "profile" {
		return r.handoffRun("--summary=profile reports timings", stdin)
	}
	r.formatPaths(p.rest)
	if r.handoff != "" {
		return r.handoffRun(r.handoff, stdin)
	}
	if o.summary {
		secs := fmt.Sprintf("%.2f", float64(time.Since(start).Milliseconds())/1000)
		switch r.files {
		case 0:
			fmt.Fprintf(r.out, "Formatted no files in %s seconds.\n", secs)
		case 1:
			fmt.Fprintf(r.out, "Formatted 1 file (%d changed) in %s seconds.\n", r.chgd, secs)
		default:
			fmt.Fprintf(r.out, "Formatted %d files (%d changed) in %s seconds.\n", r.files, r.chgd, secs)
		}
	}
	return r.exit
}

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// resolve combines the command line with the package config and analysis options.
func (r *runner) resolve(file, display string) format.Options {
	fo := format.Options{LanguageVersion: latestVersion, Indent: r.o.indent, PageWidth: r.o.pageWidth, ExperimentFlags: r.o.experiments}
	if file != "" {
		if r.o.langVersion != nil {
			fo.LanguageVersion = *r.o.langVersion
		} else if v := r.cache.findLanguageVersion(file, display); v != nil {
			fo.LanguageVersion = *v
		}
		if fo.PageWidth == 0 || r.o.commas == nil {
			cfg := r.cache.findFormatterOptions(file)
			if fo.PageWidth == 0 {
				fo.PageWidth = cfg.pageWidth
				fo.PageWidthSet = cfg.pageWidthSet
			}
			if r.o.commas == nil && cfg.trailingCommas != nil {
				fo.TrailingCommas = *cfg.trailingCommas
			}
		}
	} else if r.o.langVersion != nil {
		fo.LanguageVersion = *r.o.langVersion
	}
	if r.o.commas != nil {
		fo.TrailingCommas = *r.o.commas
	}
	if fo.PageWidth == 0 && !fo.PageWidthSet {
		fo.PageWidth = 80
	}
	return fo
}

func (r *runner) formatStdin(stdin io.Reader, name string, named bool, selection *[2]int) {
	data, err := io.ReadAll(stdin)
	if err != nil {
		r.errf("Could not read stdin: %v\n", err)
		r.exit = 255
		return
	}
	replay := func(reason string) { r.exit = r.handoffRun(reason, bytes.NewReader(data)) }
	if !utf8.Valid(data) {
		replay("stdin is not valid UTF-8")
		return
	}
	src := strings.TrimPrefix(string(data), "\ufeff")
	source := format.NewSourceCode(src, true).WithSelection(0, 0)
	if selection != nil {
		n := format.Length16(src)
		if start, length := selection[0], selection[1]; start < 0 || start > n || length < 0 || length > n-start {
			replay("selection is outside the text")
			return
		}
		source.WithSelection(selection[0], selection[1])
	}
	display := name
	configPath := name
	if !named {
		display, name = "stdin", "."
	} else if name == "" {
		name, configPath = ".", "stdin"
	}
	var warnings []string
	r.cache.stderr = func(f string, a ...any) { warnings = append(warnings, fmt.Sprintf(f, a...)) }
	fo := r.resolve(configPath, display)
	if r.cache.handoff != "" {
		replay(r.cache.handoff)
		return
	}
	out, err := FormatSourceNamed(source, name, fo)
	if errors.Is(err, format.ErrShortStyle) {
		if r.o.output == "json" || selection != nil {
			replay("the selection of short style code is tracked by dart format")
			return
		}
		var text string
		text, err = formatWithDart(src, name, fo)
		out = &format.SourceCode{Text: text}
	}
	for _, w := range warnings {
		r.errf("%s", w)
	}
	switch {
	case err == nil:
		var sel *[2]int
		if out.HasSelection {
			sel = &[2]int{out.SelectionStart, out.SelectionLength}
		}
		r.afterFile(nil, nil, display, out.Text, sel, src != out.Text)
	case syntaxMessage(err) != "":
		r.errf("%s\n", syntaxMessage(err))
		r.exit = 65
	default:
		r.errf("Hit a bug in the formatter when formatting stdin.\nPlease report at: github.com/dart-lang/dart_style/issues\n%v\n", err)
		r.exit = 70
	}
}

func syntaxMessage(err error) string {
	var fe *format.FormatterException
	var de *DartSyntaxError
	switch {
	case errors.As(err, &fe), errors.As(err, &de):
		return err.Error()
	}
	return ""
}

func (r *runner) formatPaths(paths []string) {
	var steps []step
	var jobs []*job
	last := map[fileKey]*job{}
	r.cache.stderr = func(f string, args ...any) {
		steps = append(steps, step{msg: fmt.Sprintf(f, args...)})
	}
	for _, path := range paths {
		g := &group{}
		add := func(file, display string) {
			j := &job{path: file, display: display, fo: r.resolve(file, display), grp: g, result: make(chan jobResult, 1), emitted: make(chan struct{})}
			if r.o.output == "write" {
				key := writeKey(file)
				j.prev, last[key] = last[key], j
			}
			jobs = append(jobs, j)
			steps = append(steps, step{j: j})
		}
		if st, err := os.Stat(path); err == nil && st.IsDir() {
			for _, f := range listDartFiles(path, r.o.followLinks) {
				add(f, filepath.Clean(f))
			}
			steps = append(steps, step{grp: g})
		} else if err == nil && st.Mode().IsRegular() {
			add(path, path)
			steps = append(steps, step{grp: g})
		} else {
			steps = append(steps, step{msg: fmt.Sprintf("No file or directory found at \"%s\".\n", path)})
		}
	}
	if r.cache.handoff != "" {
		r.handoff = r.cache.handoff
		return
	}
	// dart format would run once per short-style file; one dart format for the whole run
	// is faster, and nothing has been written yet.
	for _, j := range jobs {
		version := j.fo.LanguageVersion
		if data, err := os.ReadFile(j.path); err == nil && utf8.Valid(data) {
			scanner.ScanDirectives(data, &scanner.ScannerConfiguration{}, func(_ *scanner.Utf8BytesScanner, token *scanner.Token) {
				v := format.Version{Major: token.Major(), Minor: token.Minor()}
				if v.Major >= 0 && v.Minor >= 0 && v.Compare(latestVersion) <= 0 {
					version = v
				}
			})
		}
		if format.ShortStyle(version) {
			r.handoff = fmt.Sprintf("%s uses the short style (language version %d.%d, below 3.7), which is not ported", j.display, version.Major, version.Minor)
			return
		}
	}
	r.formatJobs(steps, jobs)
}

func (r *runner) formatJobs(steps []step, jobs []*job) {
	next := make(chan *job)
	workers := runtime.GOMAXPROCS(0)
	// Let workers run ahead of slow files without retaining every result.
	pending := make(chan struct{}, workers*8)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range next {
				j.result <- j.format(r.o.output)
			}
		}()
	}
	go func() {
		for _, j := range jobs {
			pending <- struct{}{}
			next <- j
		}
		close(next)
	}()
	for _, s := range steps {
		switch {
		case s.j != nil:
			r.emit(s.j, <-s.j.result)
			<-pending
		case s.grp != nil:
			if s.grp.failed {
				r.exit = 65
			}
		default:
			r.errf("%s", s.msg)
		}
	}
	wg.Wait()
}

func resolvedPath(path string) (string, error) {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(target)
}

func (j *job) format(output string) jobResult {
	if j.prev != nil {
		<-j.prev.emitted // the same path was given twice: dart reads it after writing it
	}
	var raw string
	var err error
	var result jobResult
	if output == "write" {
		result.snapshot, err = snapshotFile(j.path)
		if err == nil {
			raw = result.snapshot.raw
		}
	} else {
		var data []byte
		data, err = os.ReadFile(j.path)
		raw = string(data)
	}
	if err == nil && !utf8.ValidString(raw) {
		err = fmt.Errorf("FileSystemException: Failed to decode data using encoding 'utf-8', path = '%s'", j.path)
	}
	if err != nil {
		return jobResult{err: err}
	}
	src := strings.TrimPrefix(raw, "\ufeff")
	result.out, result.err = FormatNamed(src, j.path, j.fo)
	result.changed = src != result.out
	if output == "none" {
		result.out = ""
	}
	return result
}

func (r *runner) emit(j *job, result jobResult) {
	defer close(j.emitted)
	if result.err == nil {
		r.afterFile(j, result.snapshot, j.display, result.out, nil, result.changed)
		return
	}
	j.grp.failed = true
	if m := syntaxMessage(result.err); m != "" {
		r.errf("%s\n", m)
	} else {
		r.errf("Hit a bug in the formatter when formatting %s.\nPlease report at github.com/dart-lang/dart_style/issues.\n%v\n", j.display, result.err)
	}
}

// afterFile is FormatterOptions.afterFile: summary counts, writing, showing, exit code.
// j is nil for stdin.
func (r *runner) afterFile(j *job, snapshot *fileSnapshot, display, out string, sel *[2]int, changed bool) {
	overwritten := false
	if changed && r.o.output == "write" {
		overwritten = true
		if err := snapshot.replace(j.path, out); err != nil {
			var errno syscall.Errno
			if errors.Is(err, errRestoreOriginal) || !errors.As(err, &errno) {
				j.grp.failed = true
				r.errf("Could not overwrite %s: %v\n", display, err)
				return
			}
			text := errno.Error()
			text = strings.ToUpper(text[:1]) + text[1:]
			r.errf("Could not overwrite %s: %s (error code %d)\n", display, text, int(errno))
		}
	}
	r.files++
	if changed {
		r.chgd++
	}
	change := func() {
		if overwritten {
			fmt.Fprintf(r.out, "Formatted %s\n", display)
		} else {
			fmt.Fprintf(r.out, "Changed %s\n", display)
		}
	}
	showFile := true
	switch r.o.show {
	case "all":
		if changed {
			change()
		} else {
			fmt.Fprintf(r.out, "Unchanged %s\n", display)
		}
	case "changed":
		if changed {
			change()
		}
		showFile = changed
	}
	if showFile {
		switch r.o.output {
		case "show":
			r.out.WriteString(out)
		case "json":
			start, length := -1, -1
			if sel != nil {
				start, length = sel[0], sel[1]
			}
			fmt.Fprintf(r.out, "{\"path\":%s,\"source\":%s,\"selection\":{\"offset\":%d,\"length\":%d}}\n", jsonString(display), jsonString(out), start, length)
		}
	}
	if r.o.setExit && changed {
		r.exit = 1
	}
}

// listDartFiles is _processDirectory's file list: every .dart file below dir, links
// skipped unless follow (then links to files and directories count as what they point
// to), anything below a path component that starts with "." dropped, sorted by path in
// UTF-16 code units. Directory.listSync order does not matter because Dart sorts too.
func listDartFiles(dir string, follow bool) []string {
	var files []string
	seen := map[string]bool{}
	var walk func(cur string)
	walk = func(cur string) {
		if follow {
			real, err := filepath.EvalSymlinks(cur)
			if err != nil || seen[real] {
				return
			}
			seen[real] = true
			defer delete(seen, real)
		}
		entries, err := os.ReadDir(cur)
		if err != nil {
			return
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			path := cur + "/" + name
			if strings.HasSuffix(cur, "/") {
				path = cur + name
			}
			typ := e.Type()
			if typ&fs.ModeSymlink != 0 {
				st, err := os.Stat(path)
				if !follow || err != nil {
					continue
				}
				typ = st.Mode().Type()
			}
			switch {
			case typ.IsDir():
				walk(path)
			case typ.IsRegular() && strings.HasSuffix(name, ".dart"):
				files = append(files, path)
			}
		}
	}
	walk(dir)
	keys := make(map[string][]uint16, len(files))
	for _, f := range files {
		keys[f] = utf16.Encode([]rune(f))
	}
	slices.SortFunc(files, func(a, b string) int { return slices.Compare(keys[a], keys[b]) })
	return files
}
