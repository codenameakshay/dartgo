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
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/format"
	"github.com/codenameakshay/dartgo/internal/replay"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

var (
	utf8BOM     = []byte{0xef, 0xbb, 0xbf}
	readBufPool = sync.Pool{
		New: func() any {
			b := make([]byte, 0, 32<<10)
			return &b
		},
	}
)

var (
	//go:embed help.txt
	helpText string
	//go:embed help_verbose.txt
	helpVerboseText string
)

// latestVersion is the newest language version (dart_version_history.dart).
var latestVersion = format.LatestLanguageVersion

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
	optHash       [32]byte
	grp           *group
	prev          *job // earlier job for the same file: wait until it has been written
	precomputed   *jobResult
	prefetched    *readResult
	inShortBatch  bool
	result        chan jobResult
	emitted       chan struct{}
}

type readResult struct {
	src         string
	snapshot    *fileSnapshot
	cacheKey    [32]byte
	hasCacheKey bool
	statInfo    os.FileInfo
	readTimeNs  int64
	err         error
}

type probeResult struct {
	res        *jobResult
	read       *readResult
	shortStyle bool
	shortVer   format.Version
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
	out       *bufio.Writer
	stdout    io.Writer
	errw      io.Writer
	args      []string
	dart      string
	o         options
	exit      int
	cache     *configCache
	fcache    *formatCache
	optHashes map[formatOptionsKey][32]byte
	files     int
	chgd      int
	// handoff is why the run goes to the real dart format ("" for no hand-off).
	handoff string
	// rec records the run so that an unchanged repeat is only printed again.
	rec *replay.Recorder
	// rawErrw is errw without recording: a hand-off gives the real stream to dart.
	rawErrw io.Writer
}

func (r *runner) optionsHash(fo format.Options) [32]byte {
	if r.optHashes == nil {
		r.optHashes = make(map[formatOptionsKey][32]byte, 4)
	}
	k := makeFormatOptionsKey(fo)
	if h, ok := r.optHashes[k]; ok {
		return h
	}
	h := formatOptionsHash(fo)
	r.optHashes[k] = h
	return h
}

func (r *runner) errf(f string, a ...any) {
	r.out.Flush()
	fmt.Fprintf(r.errw, f, a...)
}

// handoffRun hands the whole run to dart format. stdin is what dart reads.
func (r *runner) handoffRun(reason string, stdin io.Reader) int {
	r.out.Flush()
	return handoff(r.dart, reason, r.args, stdin, r.stdout, r.rawErrw)
}

// Run is `dartgo format`: it behaves like `dart format` (dart_style, see
// dart_style.pin), handing the run to the real dart format whenever it cannot
// guarantee the same output (see docs/format.md). It returns the process exit code.
func Run(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	if os.Getenv(dartChildEnv) == "1" {
		fmt.Fprintln(stderr, "dartgo: dart invoked dartgo format recursively")
		return 1
	}
	rec := replay.Record(append([]string{"format"}, args...))
	recordLookup(rec.Inputs())
	r := &runner{
		out: bufio.NewWriterSize(rec.Stdout(stdout), 1<<16), stdout: stdout, errw: rec.Stderr(stderr), rawErrw: stderr,
		args: args, dart: locateDart(), rec: rec,
	}
	defer r.out.Flush()
	recordDart(rec.Inputs(), r.dart)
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
	if len(p.rest) == 0 || o.output != "none" && o.output != "write" || o.followLinks {
		rec.Inputs().Reject()
	}
	r.cache = newConfigCache(r.errf)
	r.cache.inputs = rec.Inputs()
	start := time.Now()
	if len(p.rest) == 0 {
		r.formatStdin(stdin, p.opt("stdin-name", ""), p.was("stdin-name"), selection)
		return r.exit
	}
	if summary == "profile" {
		return r.handoffRun("--summary=profile reports timings", stdin)
	}
	r.fcache = openFormatCache()
	if r.fcache != nil {
		defer r.fcache.save()
	}
	recordPaths(rec.Inputs(), p.rest)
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
		r.out.Flush()
		rec.Elapsed(" in ", secs, 2)
	}
	r.out.Flush()
	// A run that wrote files or failed is not repeated by printing its output.
	if (r.exit == 0 || r.exit == 1) && (o.output == "none" || r.chgd == 0) {
		rec.Save(r.exit)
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
	if errors.Is(err, format.ErrShortStyle) || (err != nil && format.ShortStyle(effectiveVersion(src, fo.LanguageVersion))) {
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
			fo := r.resolve(file, display)
			j := &job{path: file, display: display, fo: fo, grp: g, result: make(chan jobResult, 1)}
			if r.fcache != nil {
				j.optHash = r.optionsHash(fo)
			}
			if r.o.output == "write" {
				key := writeKey(file)
				if prev := last[key]; prev != nil {
					if prev.emitted == nil {
						prev.emitted = make(chan struct{})
					}
					j.prev = prev
				}
				last[key] = j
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
	if len(jobs) == 0 {
		r.formatJobs(steps, jobs)
		return
	}

	shortByConfig := 0
	for _, j := range jobs {
		if format.ShortStyle(j.fo.LanguageVersion) {
			shortByConfig++
		}
	}

	var shortBatch []*job
	switch {
	case shortByConfig == 0:
		// Fast path for Dart >= 3.7 repos: probe only the first job so tall-only runs
		// avoid a double-read pre-scan. If it is tall, stream the rest immediately.
		p0 := probeJob(jobs[0], r.o.output, r.fcache)
		if !p0.shortStyle {
			jobs[0].precomputed = p0.res
			if r.dart == "" {
				// Without dart a later short-style file cannot be formatted, so find
				// it now, before any tall file is written.
				for i, pr := range probeJobsParallel(jobs[1:], r.o.output, r.fcache) {
					shortBatch = applyProbe(shortBatch, jobs[i+1], pr)
				}
			}
		} else {
			probes := probeJobsParallel(jobs[1:], r.o.output, r.fcache)
			allShort := true
			for _, pr := range probes {
				if !pr.shortStyle {
					allShort = false
					break
				}
			}
			if allShort {
				r.handoff = shortStyleReason(jobs[0].display, p0.shortVer)
				return
			}
			shortBatch = applyProbe(shortBatch, jobs[0], p0)
			for i, pr := range probes {
				shortBatch = applyProbe(shortBatch, jobs[i+1], pr)
			}
		}

	case shortByConfig == len(jobs):
		// All jobs are short-style by package_config / --language-version. Keep the
		// single-process whole-run handoff unless a file overrides to >= 3.7.
		probes := probeJobsParallel(jobs, r.o.output, r.fcache)
		allShort := true
		for _, pr := range probes {
			if !pr.shortStyle {
				allShort = false
				break
			}
		}
		if allShort {
			r.handoff = shortStyleReason(jobs[0].display, probes[0].shortVer)
			return
		}
		for i, pr := range probes {
			shortBatch = applyProbe(shortBatch, jobs[i], pr)
		}

	default:
		// Mixed tall + short by package_config (e.g. a 3.7+ repo with a <3.7 example/).
		// Format tall files natively in parallel and batch only the short files into
		// dart format unless every file turns out to be short-style.
		var tallJobs, shortConfigJobs []*job
		for _, j := range jobs {
			if format.ShortStyle(j.fo.LanguageVersion) {
				shortConfigJobs = append(shortConfigJobs, j)
			} else {
				tallJobs = append(tallJobs, j)
			}
		}
		foundTall := false
		var tallProbes []probeResult
		p0 := probeJob(tallJobs[0], outputFor(tallJobs[0], r.o.output), r.fcache)
		if !p0.shortStyle {
			foundTall = true
			tallProbes = []probeResult{p0}
		} else {
			rest := probeJobsParallel(tallJobs[1:], r.o.output, r.fcache)
			tallProbes = make([]probeResult, len(tallJobs))
			tallProbes[0] = p0
			copy(tallProbes[1:], rest)
			for _, pr := range rest {
				if !pr.shortStyle {
					foundTall = true
					break
				}
			}
		}
		shortProbes := probeJobsParallel(shortConfigJobs, r.o.output, r.fcache)
		if !foundTall {
			for _, pr := range shortProbes {
				if !pr.shortStyle {
					foundTall = true
					break
				}
			}
		}
		if !foundTall {
			firstVer := tallProbes[0].shortVer
			if jobs[0] == shortConfigJobs[0] {
				firstVer = shortProbes[0].shortVer
			}
			r.handoff = shortStyleReason(jobs[0].display, firstVer)
			return
		}
		for i, pr := range tallProbes {
			shortBatch = applyProbe(shortBatch, tallJobs[i], pr)
		}
		for i, pr := range shortProbes {
			shortBatch = applyProbe(shortBatch, shortConfigJobs[i], pr)
		}
	}

	if len(shortBatch) > 0 && r.dart == "" {
		// No dart to format the short files: hand off before writing the tall ones.
		r.handoff = shortBatch[0].display + " uses the short style (language version below 3.7), which is not ported"
		return
	}
	r.formatJobsWithShortBatch(steps, jobs, shortBatch)
}

func shortStyleReason(display string, version format.Version) string {
	return fmt.Sprintf("%s uses the short style (language version %d.%d, below 3.7), which is not ported", display, version.Major, version.Minor)
}

func outputFor(j *job, output string) string {
	if j.prev != nil {
		return "none"
	}
	return output
}

func effectiveVersion(src string, base format.Version) format.Version {
	version := base
	maxVer := format.Version{Major: features.CurrentVersion.Major, Minor: features.CurrentVersion.Minor}
	scanner.ScanDirectives([]byte(src), &scanner.ScannerConfiguration{}, func(_ *scanner.Utf8BytesScanner, token *scanner.Token) {
		v := format.Version{Major: token.Major(), Minor: token.Minor()}
		if v.Major >= 0 && v.Minor >= 0 && v.Compare(maxVer) <= 0 {
			version = v
		}
	})
	return version
}

func makeJobResult(src, out string, err error, snap *fileSnapshot, output string) jobResult {
	res := jobResult{out: out, snapshot: snap, err: err}
	if err == nil {
		res.changed = src != out
		if output == "none" {
			res.out = ""
		}
	}
	return res
}

func recordFormatResult(fcache *formatCache, key [32]byte, hasKey bool, optHash [32]byte, statInfo os.FileInfo, readTimeNs int64, output string, res jobResult) {
	if fcache == nil || !hasKey || res.err != nil {
		return
	}
	status := cacheStatusClean
	if res.changed {
		status = cacheStatusDirty
	}
	fcache.put(key, status)
	if fcache.stat != nil && statInfo != nil && !(output == "write" && res.changed) {
		fcache.stat.put(statInfo, optHash, status, readTimeNs)
	}
}

func probeJob(j *job, output string, fcache *formatCache) probeResult {
	hitRes, rr, hit := j.readAndCheckCache(fcache, output)
	if hit {
		return probeResult{res: &hitRes}
	}
	if rr.err != nil {
		if format.ShortStyle(j.fo.LanguageVersion) {
			return probeResult{res: &jobResult{err: rr.err}, shortStyle: true, shortVer: j.fo.LanguageVersion}
		}
		return probeResult{res: &jobResult{err: rr.err}}
	}
	if format.ShortStyle(j.fo.LanguageVersion) {
		v := effectiveVersion(rr.src, j.fo.LanguageVersion)
		if format.ShortStyle(v) {
			return probeResult{read: rr, shortStyle: true, shortVer: v}
		}
		if fcache != nil && rr.hasCacheKey {
			status := fcache.get(rr.cacheKey)
			if status == cacheStatusClean {
				res := jobResult{changed: false}
				if output != "none" && output != "write" {
					res.out = rr.src
				}
				return probeResult{res: &res}
			}
			if status == cacheStatusDirty && output == "none" && j.prev == nil {
				return probeResult{res: &jobResult{changed: true}}
			}
		}
		out, ferr := FormatNative(rr.src, j.fo)
		nameSyntaxError(ferr, j.path)
		res := makeJobResult(rr.src, out, ferr, rr.snapshot, output)
		recordFormatResult(fcache, rr.cacheKey, rr.hasCacheKey, j.optHash, nil, 0, output, res)
		return probeResult{res: &res}
	}
	out, ferr := FormatNative(rr.src, j.fo)
	if errors.Is(ferr, format.ErrShortStyle) {
		v := effectiveVersion(rr.src, j.fo.LanguageVersion)
		return probeResult{read: rr, shortStyle: true, shortVer: v}
	}
	if ferr != nil {
		if v := effectiveVersion(rr.src, j.fo.LanguageVersion); format.ShortStyle(v) {
			return probeResult{read: rr, shortStyle: true, shortVer: v}
		}
		nameSyntaxError(ferr, j.path)
	}
	res := makeJobResult(rr.src, out, ferr, rr.snapshot, output)
	recordFormatResult(fcache, rr.cacheKey, rr.hasCacheKey, j.optHash, rr.statInfo, rr.readTimeNs, output, res)
	return probeResult{res: &res}
}

func probeJobsParallel(jobs []*job, output string, fcache *formatCache) []probeResult {
	res := make([]probeResult, len(jobs))
	if len(jobs) == 0 {
		return res
	}
	workers := min(runtime.GOMAXPROCS(0), len(jobs))
	if workers <= 1 || len(jobs) == 1 {
		for i, j := range jobs {
			res[i] = probeJob(j, outputFor(j, output), fcache)
		}
		return res
	}
	next := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				res[i] = probeJob(jobs[i], outputFor(jobs[i], output), fcache)
			}
		}()
	}
	for i := range jobs {
		next <- i
	}
	close(next)
	wg.Wait()
	return res
}

func applyProbe(shortBatch []*job, j *job, pr probeResult) []*job {
	if j.prev != nil {
		return shortBatch
	}
	if pr.res != nil {
		j.precomputed = pr.res
		return shortBatch
	}
	if pr.shortStyle && pr.read != nil {
		j.prefetched = pr.read
		j.inShortBatch = true
		return append(shortBatch, j)
	}
	return shortBatch
}

func (r *runner) formatJobs(steps []step, jobs []*job) {
	r.formatJobsWithShortBatch(steps, jobs, nil)
}

func (r *runner) formatJobsWithShortBatch(steps []step, jobs []*job, shortBatch []*job) {
	if len(shortBatch) == 0 && len(jobs) > 0 {
		allPrecomputed := true
		for _, j := range jobs {
			if j.precomputed == nil {
				allPrecomputed = false
				break
			}
		}
		if allPrecomputed {
			for _, s := range steps {
				switch {
				case s.j != nil:
					res := *s.j.precomputed
					s.j.precomputed = nil
					r.emit(s.j, res)
				case s.grp != nil:
					if s.grp.failed {
						r.exit = 65
					}
				default:
					r.errf("%s", s.msg)
				}
			}
			return
		}
	}

	var batchResults map[*job]string
	var batchDone chan struct{}
	if len(shortBatch) >= 2 {
		items := make([]shortBatchItem, 0, len(shortBatch))
		for _, j := range shortBatch {
			if j.prefetched != nil && j.prefetched.err == nil {
				items = append(items, shortBatchItem{job: j, src: j.prefetched.src, fo: j.fo})
			}
		}
		if len(items) >= 2 {
			batchDone = make(chan struct{})
			go func() {
				defer close(batchDone)
				batchResults = formatBatchWithDart(r.dart, items)
			}()
		}
	}

	next := make(chan *job)
	workers := min(runtime.GOMAXPROCS(0), max(1, len(jobs)))
	// Let workers run ahead of slow files without retaining every result.
	pending := make(chan struct{}, workers*8)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range next {
				j.result <- j.formatWithBatch(r.o.output, r.fcache, batchDone, &batchResults)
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
	if batchDone != nil {
		<-batchDone
	}
}

func resolvedPath(path string) (string, error) {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(target)
}

func (j *job) read(output string) (string, *fileSnapshot, error) {
	var raw string
	var snap *fileSnapshot
	var err error
	if output == "write" {
		snap, err = snapshotFile(j.path)
		if err == nil {
			raw = snap.raw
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
		return "", nil, err
	}
	return strings.TrimPrefix(raw, "\ufeff"), snap, nil
}

func readIntoPoolBuf(f *os.File, size int64) (*[]byte, []byte, error) {
	bp := readBufPool.Get().(*[]byte)
	buf := (*bp)[:0]
	if size > 0 {
		need := int(size) + 1
		if int64(need) == size+1 && cap(buf) < need {
			buf = make([]byte, 0, need)
		}
	}
	for {
		if len(buf) == cap(buf) {
			buf = append(buf, 0)[:len(buf)]
		}
		m, err := f.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+m]
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			*bp = buf
			return bp, buf, err
		}
	}
}

func putReadBuf(bp *[]byte) {
	if bp != nil && cap(*bp) <= 256<<10 {
		*bp = (*bp)[:0]
		readBufPool.Put(bp)
	}
}

func (j *job) readAndCheckCache(fcache *formatCache, output string) (jobResult, *readResult, bool) {
	if fcache == nil {
		src, snap, err := j.read(output)
		return jobResult{}, &readResult{src: src, snapshot: snap, err: err}, false
	}

	tallConfig := !format.ShortStyle(j.fo.LanguageVersion)
	var readTimeNs int64
	if tallConfig && fcache.stat != nil {
		readTimeNs = time.Now().UnixNano()
	}

	var bp *[]byte
	var data []byte
	var info os.FileInfo
	var postInfo os.FileInfo
	var reliableFS bool
	var err error
	var f *os.File
	// Always open read-only before consulting the stat index so permission checks
	// (including supplementary groups/ACLs) and close-to-open revalidation run on
	// every file; a stat hit then skips reading bytes, UTF-8 checks, and SHA-256.
	f, err = os.Open(j.path)
	if err == nil {
		info, err = f.Stat()
		if err == nil && output == "write" && !info.Mode().IsRegular() {
			err = errUnsafeReplacement
		}
		if err == nil && tallConfig && fcache.stat != nil {
			reliableFS = isReliableLocalStatFS(f, info)
			if reliableFS && fcache.stat.count > 0 && (output == "none" || output == "write") && j.prev == nil {
				if status := fcache.stat.get(info, j.optHash); status == cacheStatusClean {
					f.Close()
					if onStatIndexHit != nil {
						onStatIndexHit(j.path)
					}
					return jobResult{changed: false}, nil, true
				} else if status == cacheStatusDirty && output == "none" {
					f.Close()
					if onStatIndexHit != nil {
						onStatIndexHit(j.path)
					}
					return jobResult{changed: true}, nil, true
				}
			}
		}
		if err == nil {
			bp, data, err = readIntoPoolBuf(f, info.Size())
			if err == nil && reliableFS {
				postInfo, _ = f.Stat()
			}
		}
		f.Close()
	}
	defer putReadBuf(bp)
	if err != nil {
		return jobResult{}, &readResult{err: err}, false
	}

	var stableInfo os.FileInfo
	if reliableFS && info != nil && postInfo != nil && int64(len(data)) == info.Size() && sameFileStat(info, postInfo) {
		stableInfo = info
	}

	// Check the content-addressed cache before utf8.Valid for tall-style configs:
	// invalid UTF-8 and short-style files are never cached, so any hit is guaranteed
	// to have already passed UTF-8 validation and native tall formatting.
	trimmed := bytes.TrimPrefix(data, utf8BOM)
	key := formatCacheKeyBytes(j.optHash, trimmed)
	if tallConfig {
		status := fcache.get(key)
		if status == cacheStatusClean {
			if fcache.stat != nil && stableInfo != nil {
				fcache.stat.put(stableInfo, j.optHash, cacheStatusClean, readTimeNs)
			}
			res := jobResult{changed: false}
			if output != "none" && output != "write" {
				res.out = string(trimmed)
			}
			return res, nil, true
		}
		if status == cacheStatusDirty && output == "none" && j.prev == nil {
			if fcache.stat != nil && stableInfo != nil {
				fcache.stat.put(stableInfo, j.optHash, cacheStatusDirty, readTimeNs)
			}
			return jobResult{changed: true}, nil, true
		}
	}

	if !utf8.Valid(data) {
		return jobResult{}, &readResult{err: fmt.Errorf("FileSystemException: Failed to decode data using encoding 'utf-8', path = '%s'", j.path)}, false
	}

	src := string(trimmed)
	var snap *fileSnapshot
	if output == "write" {
		target, rerr := resolvedPath(j.path)
		if rerr != nil {
			return jobResult{}, &readResult{err: rerr}, false
		}
		raw := src
		if len(trimmed) != len(data) {
			raw = string(data)
		}
		snap = &fileSnapshot{target: target, info: info, raw: raw}
	}
	rr := &readResult{
		src:         src,
		snapshot:    snap,
		cacheKey:    key,
		hasCacheKey: true,
		statInfo:    stableInfo,
		readTimeNs:  readTimeNs,
	}
	return jobResult{}, rr, false
}

func (j *job) formatWithBatch(output string, fcache *formatCache, batchDone <-chan struct{}, batchResults *map[*job]string) jobResult {
	if j.precomputed != nil {
		res := *j.precomputed
		j.precomputed = nil
		return res
	}
	if j.prev != nil {
		<-j.prev.emitted // the same path was given twice: dart reads it after writing it
	}
	var src string
	var snap *fileSnapshot
	var cacheKey [32]byte
	var hasCacheKey bool
	var statInfo os.FileInfo
	var readTimeNs int64
	var err error
	if j.prefetched != nil {
		src, snap, cacheKey, hasCacheKey, statInfo, readTimeNs, err = j.prefetched.src, j.prefetched.snapshot, j.prefetched.cacheKey, j.prefetched.hasCacheKey, j.prefetched.statInfo, j.prefetched.readTimeNs, j.prefetched.err
		j.prefetched = nil
	} else {
		hitRes, rr, hit := j.readAndCheckCache(fcache, output)
		if hit {
			return hitRes
		}
		src, snap, cacheKey, hasCacheKey, statInfo, readTimeNs, err = rr.src, rr.snapshot, rr.cacheKey, rr.hasCacheKey, rr.statInfo, rr.readTimeNs, rr.err
	}
	if err != nil {
		return jobResult{err: err}
	}
	if j.inShortBatch {
		if batchDone != nil {
			<-batchDone
			if out, ok := (*batchResults)[j]; ok && (out != "" || src == "") && utf8.ValidString(out) && format.EqualIgnoringWhitespace(src, out) {
				return makeJobResult(src, out, nil, snap, output)
			}
		}
		out, ferr := formatWithDart(src, j.path, j.fo)
		return makeJobResult(src, out, ferr, snap, output)
	}
	out, ferr := FormatNative(src, j.fo)
	if errors.Is(ferr, format.ErrShortStyle) || (ferr != nil && format.ShortStyle(effectiveVersion(src, j.fo.LanguageVersion))) {
		out, ferr = formatWithDart(src, j.path, j.fo)
		return makeJobResult(src, out, ferr, snap, output)
	}
	nameSyntaxError(ferr, j.path)
	res := makeJobResult(src, out, ferr, snap, output)
	recordFormatResult(fcache, cacheKey, hasCacheKey, j.optHash, statInfo, readTimeNs, output, res)
	return res
}

func (r *runner) emit(j *job, result jobResult) {
	if j.emitted != nil {
		defer close(j.emitted)
	}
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

func readDirUnsorted(dir string) ([]os.DirEntry, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	es, err := f.ReadDir(-1)
	f.Close()
	return es, err
}

// listDartFiles is _processDirectory's file list: every .dart file below dir, links
// skipped unless follow (then links to files and directories count as what they point
// to), anything below a path component that starts with "." dropped, sorted by path in
// UTF-16 code units. Directory.listSync order does not matter because Dart sorts too.
func listDartFiles(dir string, follow bool) []string {
	if follow {
		var files []string
		seen := map[string]bool{}
		var walk func(cur string)
		walk = func(cur string) {
			real, err := filepath.EvalSymlinks(cur)
			if err != nil || seen[real] {
				return
			}
			seen[real] = true
			defer delete(seen, real)
			entries, err := os.ReadDir(cur)
			if err != nil {
				return
			}
			for _, e := range entries {
				name := e.Name()
				if strings.HasPrefix(name, ".") {
					continue
				}
				path := joinDirPath(cur, name)
				typ := e.Type()
				if typ&fs.ModeSymlink != 0 {
					st, err := os.Stat(path)
					if err != nil {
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
		slices.SortFunc(files, compareUTF16)
		return files
	}

	entries, err := readDirUnsorted(dir)
	if err != nil {
		return nil
	}
	var files []string
	var subDirs []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		typ := e.Type()
		if typ&fs.ModeSymlink != 0 {
			continue
		}
		path := joinDirPath(dir, name)
		switch {
		case typ.IsDir():
			subDirs = append(subDirs, path)
		case typ.IsRegular() && strings.HasSuffix(name, ".dart"):
			files = append(files, path)
		}
	}
	if len(subDirs) == 0 {
		slices.SortFunc(files, compareUTF16)
		return files
	}
	walkNoFollow := func(root string, dst *[]string) {
		stack := []string{root}
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			es, err := readDirUnsorted(cur)
			if err != nil {
				continue
			}
			for _, e := range es {
				name := e.Name()
				if strings.HasPrefix(name, ".") {
					continue
				}
				typ := e.Type()
				if typ&fs.ModeSymlink != 0 {
					continue
				}
				path := joinDirPath(cur, name)
				switch {
				case typ.IsDir():
					stack = append(stack, path)
				case typ.IsRegular() && strings.HasSuffix(name, ".dart"):
					*dst = append(*dst, path)
				}
			}
		}
	}

	workers := min(runtime.GOMAXPROCS(0), len(subDirs))
	if workers <= 1 {
		for _, sd := range subDirs {
			walkNoFollow(sd, &files)
		}
	} else {
		perSub := make([][]string, len(subDirs))
		next := make(chan int, len(subDirs))
		for i := range subDirs {
			next <- i
		}
		close(next)
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range next {
					walkNoFollow(subDirs[i], &perSub[i])
				}
			}()
		}
		wg.Wait()
		total := len(files)
		for _, s := range perSub {
			total += len(s)
		}
		all := make([]string, 0, total)
		all = append(all, files...)
		for _, s := range perSub {
			all = append(all, s...)
		}
		files = all
	}
	slices.SortFunc(files, compareUTF16)
	return files
}

func joinDirPath(cur, name string) string {
	if strings.HasSuffix(cur, "/") {
		return cur + name
	}
	return cur + "/" + name
}
