// Package testcli implements `dartgo test`: flag parsing with flutter test's
// names, the checks that decide when the run must go to the real flutter test,
// pub and asset preparation, and the run itself.
package testcli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Config is a parsed `dartgo test` command line.
type Config struct {
	Paths          []string
	Names          []string
	PlainNames     []string
	Tags           string
	ExcludeTags    string
	Jobs           int
	UpdateGoldens  bool
	FailFast       bool
	RunSkipped     bool
	Timeout        string
	IgnoreTimeouts bool
	Seed           string
	SeedGenerated  bool
	Reporter       string
	FileReporter   string
	Defines        []string
	Pub            bool
	TestAssets     bool
	Verbose        bool

	Results        string
	IdleTimeout    time.Duration
	IdleTimeoutSet bool
	TesterThreads  int
	Batch          int
	ChunkSize      int
	CompileOnly    bool
	BatchSet       bool

	// Flutter holds the original arguments without dartgo's own flags, for a hand-off.
	Flutter []string
}

type optionKind int

const (
	valueOpt optionKind = iota
	multiOpt
	flagOpt
	negatableOpt
)

type option struct {
	name string
	abbr byte
	kind optionKind
}

var options = []option{
	{"name", 0, multiOpt},
	{"plain-name", 0, multiOpt},
	{"tags", 't', valueOpt},
	{"exclude-tags", 'x', valueOpt},
	{"concurrency", 'j', valueOpt},
	{"reporter", 'r', valueOpt},
	{"file-reporter", 0, valueOpt},
	{"timeout", 0, valueOpt},
	{"test-randomize-ordering-seed", 0, valueOpt},
	{"dart-define", 'D', multiOpt},
	{"dart-define-from-file", 0, multiOpt},
	{"update-goldens", 0, flagOpt},
	{"ignore-timeouts", 0, flagOpt},
	{"fail-fast", 0, negatableOpt},
	{"run-skipped", 0, negatableOpt},
	{"test-assets", 0, negatableOpt},
	{"pub", 0, negatableOpt},
	{"dartgo-verbose", 0, flagOpt},
	{"dartgo-results", 0, valueOpt},
	{"dartgo-idle-timeout", 0, valueOpt},
	{"dartgo-tester-concurrency", 0, valueOpt},
	{"dartgo-chunk", 0, valueOpt},
	{"dartgo-compile-only", 0, flagOpt},
	{"dartgo-batch", 0, valueOpt},
}

func lookup(name string) (option, bool) {
	for _, o := range options {
		if o.name == name {
			return o, true
		}
	}
	return option{}, false
}

func lookupAbbr(c byte) (option, bool) {
	for _, o := range options {
		if o.abbr == c {
			return o, true
		}
	}
	return option{}, false
}

var reporters = map[string]bool{"compact": true, "expanded": true, "failures-only": true, "github": true, "json": true, "silent": true}
var lineTarget = regexp.MustCompile(`:\d+(?::\d+)?$`)

// Parse reads args the way flutter test's argument parser does. A non-empty
// handoff is the reason the whole run must go to the real flutter test.
func Parse(args []string, cwd string) (cfg Config, handoff string) {
	cfg = Config{Pub: true, TestAssets: true, Flutter: flutterArgs(args)}
	values := map[string][]string{}
	flags := map[string]bool{}
	bad := func(format string, a ...any) { handoff = fmt.Sprintf(format, a...) }
	set := func(o option, v string) { values[o.name] = append(values[o.name], v) }
	positional := false
	for i := 0; i < len(args) && handoff == ""; i++ {
		a := args[i]
		switch {
		case positional || a == "-" || !strings.HasPrefix(a, "-"):
			cfg.Paths = append(cfg.Paths, a)
		case a == "--":
			positional = true
		case a == "-h" || a == "--help":
			bad("%s prints flutter's help", a)
		case strings.HasPrefix(a, "--"):
			name, value, hasValue := strings.Cut(a[2:], "=")
			if strings.ContainsAny(value, "\r\n") {
				bad("unsupported option %s", name)
				break
			}
			negated := false
			o, ok := lookup(name)
			if !ok {
				if base, found := strings.CutPrefix(name, "no-"); found {
					o, ok = lookup(base)
					negated = ok && o.kind == negatableOpt
					ok = negated
				}
			}
			if !ok {
				bad("unsupported option %s", a)
				break
			}
			switch o.kind {
			case flagOpt, negatableOpt:
				if hasValue && !negated {
					bad("option %s takes no value", a)
					break
				}
				flags[o.name] = !negated
			default:
				if !hasValue {
					if i+1 >= len(args) {
						bad("option %s needs a value", a)
						break
					}
					i++
					value = args[i]
				}
				set(o, value)
			}
		default:
			o, ok := lookupAbbr(a[1])
			if !ok {
				bad("unsupported option %s", a)
				break
			}
			rest := a[2:]
			if o.kind == flagOpt {
				if rest != "" {
					bad("unsupported combined option %s", a)
					break
				}
				flags[o.name] = true
				break
			}
			if rest == "" {
				if i+1 >= len(args) {
					bad("option %s needs a value", a)
					break
				}
				i++
				rest = args[i]
			} else if strings.ContainsAny(rest, "\r\n") {
				bad("unsupported combined option %s", a)
				break
			}
			set(o, rest)
		}
	}
	if handoff != "" {
		return cfg, handoff
	}
	last := func(name string) (string, bool) {
		v := values[name]
		if len(v) == 0 {
			return "", false
		}
		return v[len(v)-1], true
	}
	cfg.Names = values["name"]
	cfg.PlainNames = values["plain-name"]
	cfg.UpdateGoldens = flags["update-goldens"]
	cfg.IgnoreTimeouts = flags["ignore-timeouts"]
	cfg.Verbose = flags["dartgo-verbose"]
	cfg.CompileOnly = flags["dartgo-compile-only"]
	if v, ok := flags["fail-fast"]; ok {
		cfg.FailFast = v
	}
	if v, ok := flags["run-skipped"]; ok {
		cfg.RunSkipped = v
	}
	if v, ok := flags["test-assets"]; ok {
		cfg.TestAssets = v
	}
	if v, ok := flags["pub"]; ok {
		cfg.Pub = v
	}
	for _, name := range []string{"tags", "exclude-tags", "timeout", "reporter", "file-reporter", "test-randomize-ordering-seed", "concurrency"} {
		if v, ok := last(name); ok && v == "" {
			return cfg, fmt.Sprintf("empty --%s", name)
		}
	}
	cfg.Tags, _ = last("tags")
	cfg.ExcludeTags, _ = last("exclude-tags")
	cfg.Timeout, _ = last("timeout")
	if v, ok := last("concurrency"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return cfg, "unparsable --concurrency"
		}
		cfg.Jobs = n
	}
	for _, v := range values["reporter"] {
		if !reporters[v] {
			return cfg, "unknown reporter " + v
		}
	}
	if v, ok := last("reporter"); ok {
		switch {
		case v == "github" || v == "failures-only":
			return cfg, "reporter " + v + " is not reproduced"
		}
		cfg.Reporter = v
	}
	if v, ok := last("file-reporter"); ok {
		path, found := strings.CutPrefix(v, "json:")
		if !found || path == "" {
			return cfg, "only --file-reporter json:<path> is reproduced"
		}
		cfg.FileReporter = path
	}
	if v, ok := last("test-randomize-ordering-seed"); ok {
		if v == "random" {
			cfg.Seed = strconv.FormatUint(uint64(rand.Uint32N(4294967294))+1, 10)
			cfg.SeedGenerated = true
		} else if n, err := strconv.ParseUint(v, 10, 32); err != nil {
			return cfg, "unparsable --test-randomize-ordering-seed"
		} else {
			cfg.Seed = strconv.FormatUint(n, 10)
		}
	}
	if v, ok := last("dartgo-results"); ok {
		cfg.Results = v
	}
	if v, ok := last("dartgo-idle-timeout"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, "unparsable --dartgo-idle-timeout"
		}
		cfg.IdleTimeout, cfg.IdleTimeoutSet = d, true
	}
	if v, ok := last("dartgo-tester-concurrency"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return cfg, "unparsable --dartgo-tester-concurrency"
		}
		cfg.TesterThreads = n
	}
	if v, ok := last("dartgo-batch"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return cfg, "unparsable --dartgo-batch"
		}
		cfg.Batch, cfg.BatchSet = n, true
	}
	if v, ok := last("dartgo-chunk"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return cfg, "unparsable --dartgo-chunk"
		}
		cfg.ChunkSize = n
	}
	for _, p := range cfg.Paths {
		if strings.ContainsAny(p, "?*[") || lineTarget.MatchString(p) {
			return cfg, "test path with a query, glob or line selector"
		}
	}
	defines, why := resolveDefines(values["dart-define-from-file"], values["dart-define"], cwd)
	if why != "" {
		return cfg, why
	}
	cfg.Defines = defines
	return cfg, ""
}

// flutterArgs drops dartgo's own flags from args.
func flutterArgs(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			return append(out, args[i:]...)
		}
		var o option
		var separate bool
		if name, long := strings.CutPrefix(a, "--"); long {
			name, _, attached := strings.Cut(name, "=")
			o, _ = lookup(name)
			separate = !attached && ((o.name != "" && o.kind <= multiOpt) || flutterValueOption(name))
		} else if len(a) == 2 && a[0] == '-' {
			o, _ = lookupAbbr(a[1])
			separate = (o.name != "" && o.kind <= multiOpt) || a == "-d"
		}
		if strings.HasPrefix(o.name, "dartgo-") {
			if separate && i+1 < len(args) {
				i++
			}
			continue
		}
		out = append(out, a)
		if separate && i+1 < len(args) {
			i++
			out = append(out, args[i])
		}
	}
	return out
}

// Options Flutter accepts but does not run through the fast path. Their
// separate values are not dartgo options even if they look like them.
func flutterValueOption(name string) bool {
	switch name {
	case "coverage-path", "coverage-package", "platform", "shard-index", "total-shards",
		"frontend-server-starter-path", "enable-experiment", "DartDefines", "device-user",
		"flavor", "dds-port", "device-vmservice-port", "host-vmservice-port", "vm-service-port",
		"device-id", "wrap-column", "packages", "local-engine-src-path",
		"local-engine", "local-engine-host", "local-web-sdk", "debug-logs-dir":
		return true
	default:
		return false
	}
}

// resolveDefines turns --dart-define-from-file and --dart-define into the
// ordered key=value list flutter hands to the frontend server: file entries
// first, then --dart-define entries.
func resolveDefines(files, defines []string, cwd string) ([]string, string) {
	type entry struct{ key, value string }
	var fromFiles []entry
	index := map[string]int{}
	for _, f := range files {
		path := f
		if !filepath.IsAbs(path) {
			path = filepath.Join(cwd, path)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, "unreadable --dart-define-from-file"
		}
		if !strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
			return nil, "--dart-define-from-file with an env file"
		}
		if !utf8.Valid(b) || !json.Valid(b) {
			return nil, "unparsable --dart-define-from-file"
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			return nil, "unparsable --dart-define-from-file"
		}
		keys, err := objectKeys(b)
		if err != nil {
			return nil, "unparsable --dart-define-from-file"
		}
		for _, k := range keys {
			var text string
			switch v := m[k].(type) {
			case string:
				text = v
			case bool:
				text = strconv.FormatBool(v)
			case json.Number:
				n, err := v.Int64()
				if err != nil {
					return nil, "--dart-define-from-file with a fractional number"
				}
				text = strconv.FormatInt(n, 10)
			default:
				return nil, "--dart-define-from-file with a non-scalar value"
			}
			if at, ok := index[k]; ok {
				fromFiles[at].value = text
			} else {
				index[k] = len(fromFiles)
				fromFiles = append(fromFiles, entry{k, text})
			}
		}
	}
	var out []string
	for _, e := range fromFiles {
		out = append(out, e.key+"="+e.value)
	}
	for _, d := range defines {
		if d != "" {
			out = append(out, d)
		}
	}
	return out, ""
}

// objectKeys lists the top-level keys of a JSON object in file order.
func objectKeys(b []byte) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("not an object")
	}
	var keys []string
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		keys = append(keys, t.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}
