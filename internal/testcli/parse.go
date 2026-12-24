// Package testcli implements `dartgo test`: flag parsing with flutter test's
// names, the checks that decide when the run must go to the real flutter test,
// pub and asset preparation, and the run itself.
package testcli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/project"
)

// Config is a parsed `dartgo test` command line.
type Config struct {
	Paths          []string
	Names          []string
	PlainNames     []string
	Tags           []string
	ExcludeTags    []string
	Jobs           int
	UpdateGoldens  bool
	FailFast       bool
	RunSkipped     bool
	Timeout        string
	ConfigTimeout  bool // a loaded dart_test.yaml sets timeout
	IgnoreTimeouts bool
	Seed           string
	SeedRandom     bool
	Reporter       string
	FileReporter   string
	Defines        []string
	DefineFiles    []string // --dart-define-from-file, already part of Defines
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
	NoCache        bool
	ResultCache    bool
	BatchSet       bool

	// ParseErr is non-empty when a dartgo-specific flag was malformed or
	// unparsable. Run prints it and exits 2 rather than stripping it and
	// handing off silently to flutter test.
	ParseErr string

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
	{"tags", 't', multiOpt},
	{"exclude-tags", 'x', multiOpt},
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
	{"suppress-analytics", 0, flagOpt},
	{"machine", 0, flagOpt},
	{"platform", 0, valueOpt},
	{"track-widget-creation", 0, negatableOpt},
	{"dds", 0, negatableOpt},
	{"color", 0, negatableOpt},
	{"total-shards", 0, valueOpt},
	{"shard-index", 0, valueOpt},
	{"dartgo-verbose", 0, flagOpt},
	{"dartgo-results", 0, valueOpt},
	{"dartgo-idle-timeout", 0, valueOpt},
	{"dartgo-tester-concurrency", 0, valueOpt},
	{"dartgo-chunk", 0, valueOpt},
	{"dartgo-compile-only", 0, flagOpt},
	{"dartgo-no-cache", 0, flagOpt},
	{"dartgo-result-cache", 0, flagOpt},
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

var (
	reporters  = map[string]bool{"compact": true, "expanded": true, "failures-only": true, "github": true, "json": true, "silent": true}
	lineTarget = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`:\d+(?::\d+)?$`) })

	// DotEnvRegex mirrors flutter_tools/lib/src/runner/flutter_command.dart.
	dotEnvMultiLineRE = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\s*([a-zA-Z_]+[a-zA-Z0-9_]*)\s*=\s*"""\s*(.*)$`) })
	dotEnvKeyValueRE  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^\s*([a-zA-Z_]+[a-zA-Z0-9_]*)\s*=\s*(.*)$`) })
	dotEnvDoubleQRE   = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^"(.*)"\s*(#\s*.*)?$`) })
	dotEnvSingleQRE   = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^'(.*)'\s*(#\s*.*)?$`) })
	dotEnvBackQRE     = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile("^`(.*)`\\s*(#\\s*.*)?$") })
	dotEnvUnquotedRE  = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`^([^#\n\s]*)\s*(?:\s*#\s*(.*))?$`) })
)

// Parse reads args the way flutter test's argument parser does. A non-empty
// handoff is the reason the whole run must go to the real flutter test.
func Parse(args []string, cwd string) (cfg Config, handoff string) {
	cfg = Config{Pub: true, TestAssets: true, Flutter: flutterArgs(args)}
	values := map[string][]string{}
	flags := map[string]bool{}
	bad := func(format string, a ...any) { handoff = fmt.Sprintf(format, a...) }
	badDartgo := func(format string, a ...any) { cfg.ParseErr = fmt.Sprintf(format, a...) }
	set := func(o option, v string) { values[o.name] = append(values[o.name], v) }
	positional := false
	for i := 0; i < len(args) && handoff == "" && cfg.ParseErr == ""; i++ {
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
			negated := false
			o, ok := lookup(name)
			if !ok {
				if base, found := strings.CutPrefix(name, "no-"); found {
					o, ok = lookup(base)
					negated = ok && o.kind == negatableOpt
					ok = negated
				}
			}
			isDartgo := ok && strings.HasPrefix(o.name, "dartgo-")
			if strings.ContainsAny(value, "\r\n") {
				if isDartgo {
					badDartgo("unsupported option %s", name)
				} else {
					bad("unsupported option %s", name)
				}
				break
			}
			if !ok {
				bad("unsupported option %s", a)
				break
			}
			switch o.kind {
			case flagOpt, negatableOpt:
				if hasValue && !negated {
					if isDartgo {
						badDartgo("option %s takes no value", a)
					} else {
						bad("option %s takes no value", a)
					}
					break
				}
				flags[o.name] = !negated
			default:
				if !hasValue {
					if i+1 >= len(args) {
						if isDartgo {
							badDartgo("option %s needs a value", a)
						} else {
							bad("option %s needs a value", a)
						}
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
	if cfg.ParseErr != "" {
		return cfg, ""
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
	// Validate dartgo-specific options first so invalid --dartgo-* flags always
	// fail fast with exit 2 instead of being stripped on a hand-off.
	if v, ok := last("dartgo-results"); ok {
		cfg.Results = v
	}
	if v, ok := last("dartgo-idle-timeout"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			cfg.ParseErr = "unparsable --dartgo-idle-timeout"
			return cfg, ""
		}
		cfg.IdleTimeout, cfg.IdleTimeoutSet = d, true
	}
	if v, ok := last("dartgo-tester-concurrency"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			cfg.ParseErr = "unparsable --dartgo-tester-concurrency"
			return cfg, ""
		}
		cfg.TesterThreads = n
	}
	if v, ok := last("dartgo-batch"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			cfg.ParseErr = "unparsable --dartgo-batch"
			return cfg, ""
		}
		cfg.Batch, cfg.BatchSet = n, true
	}
	if v, ok := last("dartgo-chunk"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			cfg.ParseErr = "unparsable --dartgo-chunk"
			return cfg, ""
		}
		cfg.ChunkSize = n
	}

	cfg.Names = values["name"]
	cfg.PlainNames = values["plain-name"]
	cfg.UpdateGoldens = flags["update-goldens"]
	cfg.IgnoreTimeouts = flags["ignore-timeouts"]
	cfg.Verbose = flags["dartgo-verbose"]
	cfg.CompileOnly = flags["dartgo-compile-only"]
	cfg.NoCache = flags["dartgo-no-cache"]
	cfg.ResultCache = flags["dartgo-result-cache"]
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
	// --color/--no-color are accepted but ignored: flutter only passes --no-color
	// to package:test when the terminal lacks color support (test/runner.dart).
	if v, ok := flags["track-widget-creation"]; ok && !v {
		return cfg, "--no-track-widget-creation is not reproduced"
	}
	for _, name := range []string{"tags", "exclude-tags", "timeout", "reporter", "file-reporter", "test-randomize-ordering-seed", "concurrency", "platform", "total-shards", "shard-index"} {
		if v, ok := last(name); ok && v == "" {
			return cfg, fmt.Sprintf("empty --%s", name)
		}
	}
	for _, v := range values["platform"] {
		if v != "tester" {
			return cfg, "unsupported --platform " + v
		}
	}
	if why := validateShards(values["total-shards"], values["shard-index"]); why != "" {
		return cfg, why
	}
	cfg.Tags = values["tags"]
	cfg.ExcludeTags = values["exclude-tags"]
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
	if flags["machine"] {
		// flutter's --machine also installs an EventPrinter on stdout (commands/test.dart).
		return cfg, "--machine is not reproduced"
	}
	if v, ok := last("reporter"); ok {
		switch {
		case v == "failures-only":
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
			cfg.Seed = strconv.FormatUint(uint64(rand.Uint32N(4294967295)), 10)
			cfg.SeedRandom = true
		} else if n, err := strconv.ParseUint(v, 10, 32); err != nil {
			return cfg, "unparsable --test-randomize-ordering-seed"
		} else {
			cfg.Seed = strconv.FormatUint(n, 10)
		}
	}
	if why := applyPathQueries(&cfg); why != "" {
		return cfg, why
	}
	defines, why := resolveDefines(values["dart-define-from-file"], values["dart-define"], cwd)
	if why != "" {
		return cfg, why
	}
	cfg.Defines = defines
	cfg.DefineFiles = values["dart-define-from-file"]
	return cfg, ""
}

func validateShards(totalVals, indexVals []string) string {
	if len(totalVals) == 0 && len(indexVals) == 0 {
		return ""
	}
	if len(totalVals) == 0 || len(indexVals) == 0 {
		return "--total-shards and --shard-index must both be set"
	}
	total, err := strconv.Atoi(totalVals[len(totalVals)-1])
	if err != nil || total <= 0 {
		return "unparsable --total-shards"
	}
	idx, err := strconv.Atoi(indexVals[len(indexVals)-1])
	if err != nil || idx < 0 {
		return "unparsable --shard-index"
	}
	if idx >= total {
		return "--shard-index out of range"
	}
	if total == 1 && idx == 0 {
		return ""
	}
	// package:test shards tests inside each suite (suite.group.testCount / totalShards),
	// not by partitioning files, so multi-shard runs need package:test sharding.
	return "sharded runs (--total-shards > 1) are not reproduced"
}

// applyPathQueries translates ?name= and ?full-name= selectors
// on .dart test paths into cfg.Names / cfg.PlainNames when all paths share the
// same selector (including the common single-file IDE invocation).
func applyPathQueries(cfg *Config) string {
	var (
		hasAnyQuery bool
		commonQuery url.Values
		stripped    []string
	)
	for i, p := range cfg.Paths {
		if strings.ContainsAny(p, "*[") {
			return "test path with a query, glob or line selector"
		}
		filePart, queryPart, hasQuery := strings.Cut(p, "?")
		if lineTarget().MatchString(filePart) {
			return "test path with a query, glob or line selector"
		}
		if !hasQuery {
			if hasAnyQuery {
				return "test path with a query, glob or line selector"
			}
			continue
		}
		if !strings.HasSuffix(filePart, ".dart") || queryPart == "" {
			return "test path with a query, glob or line selector"
		}
		vals, err := url.ParseQuery(queryPart)
		if err != nil || len(vals) == 0 {
			return "test path with a query, glob or line selector"
		}
		if len(vals["name"]) > 0 && len(vals["full-name"]) > 0 {
			return "test path with a query, glob or line selector"
		}
		for k, vs := range vals {
			switch k {
			case "name", "full-name":
				if len(vs) == 0 || (k == "full-name" && len(vs) > 1) {
					return "test path with a query, glob or line selector"
				}
			default:
				return "test path with a query, glob or line selector"
			}
		}
		if !hasAnyQuery {
			if i > 0 {
				return "test path with a query, glob or line selector"
			}
			hasAnyQuery = true
			commonQuery = vals
			stripped = make([]string, len(cfg.Paths))
		} else if !sameURLValues(commonQuery, vals) {
			return "test path with a query, glob or line selector"
		}
		stripped[i] = filePart
	}
	if !hasAnyQuery {
		return ""
	}
	cfg.Paths = stripped
	cfg.Names = append(cfg.Names, commonQuery["name"]...)
	for _, fn := range commonQuery["full-name"] {
		cfg.Names = append(cfg.Names, "^"+regexp.QuoteMeta(fn)+"$")
	}
	return ""
}

func sameURLValues(a, b url.Values) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		if !slices.Equal(va, b[k]) {
			return false
		}
	}
	return true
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
	put := func(k, v string) {
		if at, ok := index[k]; ok {
			fromFiles[at].value = v
		} else {
			index[k] = len(fromFiles)
			fromFiles = append(fromFiles, entry{k, v})
		}
	}
	for _, f := range files {
		path := f
		if !filepath.IsAbs(path) {
			path = filepath.Join(cwd, path)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, "unreadable --dart-define-from-file"
		}
		if !utf8.Valid(b) {
			return nil, "unparsable --dart-define-from-file"
		}
		// Strip UTF-8 BOM if present.
		b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
		if !strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
			kvs, err := parseEnvDefineFile(string(b))
			if err != nil {
				return nil, err.Error()
			}
			for _, kv := range kvs {
				put(kv[0], kv[1])
			}
			continue
		}
		if !json.Valid(b) {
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
				raw := string(v)
				if strings.ContainsAny(raw, ".eE") {
					fv, err := v.Float64()
					if err != nil || math.IsInf(fv, 0) || math.IsNaN(fv) {
						return nil, "unparsable --dart-define-from-file"
					}
					text = (&project.Node{Kind: project.ScalarNode, Value: fv}).DartString()
				} else {
					n, err := v.Int64()
					if err != nil {
						return nil, "unparsable --dart-define-from-file"
					}
					text = strconv.FormatInt(n, 10)
				}
			default:
				return nil, "--dart-define-from-file with a non-scalar value"
			}
			put(k, text)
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

// parseEnvDefineFile mirrors flutter_tools' convertEnvFileToJsonRaw + _parseProperty.
func parseEnvDefineFile(src string) ([][2]string, error) {
	var out [][2]string
	for _, rawLine := range strings.Split(src, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if dotEnvMultiLineRE().MatchString(line) {
			return nil, fmt.Errorf("unparsable --dart-define-from-file")
		}
		m := dotEnvKeyValueRE().FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("unparsable --dart-define-from-file")
		}
		key, val := m[1], m[2]
		switch {
		case dotEnvDoubleQRE().MatchString(val):
			val = dotEnvDoubleQRE().FindStringSubmatch(val)[1]
		case dotEnvSingleQRE().MatchString(val):
			val = dotEnvSingleQRE().FindStringSubmatch(val)[1]
		case dotEnvBackQRE().MatchString(val):
			val = dotEnvBackQRE().FindStringSubmatch(val)[1]
		case dotEnvUnquotedRE().MatchString(val):
			val = dotEnvUnquotedRE().FindStringSubmatch(val)[1]
		}
		out = append(out, [2]string{key, val})
	}
	return out, nil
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
