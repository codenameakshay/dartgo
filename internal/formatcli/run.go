package formatcli

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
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
)

// dartStyleVersion is the dart_style release the output is compared against.
const dartStyleVersion = "3.1.13"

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
	out   *bufio.Writer
	errw  io.Writer
	o     options
	exit  int
	cache *configCache
	files int
	chgd  int
}

func (r *runner) errf(f string, a ...any) {
	r.out.Flush()
	fmt.Fprintf(r.errw, f, a...)
}

// Run is `dartgo format`: it behaves like `dart format` 3.1.13 (see the README note in
// tool/format-e2e.sh for the differences) and returns the process exit code.
func Run(args []string, stdin *os.File, stdout, stderr io.Writer) int {
	r := &runner{out: bufio.NewWriterSize(stdout, 1<<16), errw: stderr}
	defer r.out.Flush()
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
			fmt.Fprintf(r.out, "dart_style %s supporting Dart language versions 2.12 through %d.%d\n", dartStyleVersion, latestVersion.Major, latestVersion.Minor)
		} else {
			fmt.Fprintln(r.out, dartStyleVersion)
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
	if o.output == "json" || summary == "profile" || p.was("selection") {
		return usageErr("--output=json, --summary=profile and --selection are not supported by dartgo format.")
	}
	o.summary = summary == "line"
	if v := p.opt("language-version", ""); p.was("language-version") {
		if v == "latest" {
			o.langVersion = &latestVersion
		} else if ver, ok := parseVersion(v); ok && !strings.ContainsAny(v, "+- ") {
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
	o.followLinks, o.setExit = p.flags["follow-links"], p.flags["set-exit-if-changed"]
	for _, e := range p.vals["enable-experiment"] {
		o.experiments = append(o.experiments, strings.Split(e, ",")...)
	}
	if len(p.rest) == 0 {
		if st, err := stdin.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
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
		r.formatStdin(stdin, p.opt("stdin-name", ""), p.was("stdin-name"))
		return r.exit
	}
	r.formatPaths(p.rest)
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

func (r *runner) formatStdin(stdin io.Reader, name string, named bool) {
	data, err := io.ReadAll(stdin)
	if err != nil {
		r.errf("Could not read stdin: %v\n", err)
		r.exit = 255
		return
	}
	if !utf8.Valid(data) {
		for i := 0; i < len(data); {
			c, n := utf8.DecodeRune(data[i:])
			if c == utf8.RuneError && n == 1 {
				r.errf("FormatException: Invalid UTF-8 byte (at offset %d)\n", i)
				break
			}
			i += n
		}
		r.exit = 255
		return
	}
	src := strings.TrimPrefix(string(data), "\ufeff")
	display := name
	configPath := name
	if !named {
		display = "stdin"
	} else if name == "" {
		name, configPath = ".", "stdin"
	}
	out, err := FormatNamed(src, name, r.resolve(configPath, display))
	switch {
	case err == nil:
		r.afterFile(nil, nil, display, out, src != out)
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
		r.afterFile(j, result.snapshot, j.display, result.out, result.changed)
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
func (r *runner) afterFile(j *job, snapshot *fileSnapshot, display, out string, changed bool) {
	overwritten := false
	if changed && r.o.output == "write" {
		overwritten = true
		if err := snapshot.replace(j.path, out); err != nil {
			if !errors.Is(err, errTargetNotWritable) {
				j.grp.failed = true
				r.errf("Could not overwrite %s: %v\n", display, err)
				return
			}
			var errno syscall.Errno
			text := err.Error()
			if errors.As(err, &errno) {
				text = errno.Error()
				text = strings.ToUpper(text[:1]) + text[1:]
			}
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
	if showFile && r.o.output == "show" {
		r.out.WriteString(out)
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
