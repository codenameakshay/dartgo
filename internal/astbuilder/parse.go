package astbuilder

import (
	"os"
	"runtime/debug"
	"slices"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Result is a parsed file: the tree, the diagnostics in report order and the language version.
type Result struct {
	Unit        *ast.CompilationUnit
	Diagnostics []*diagnostic.Diagnostic
	Version     features.LibraryLanguageVersion
	// Source is the text that was parsed: valid UTF-8 without a byte order mark.
	// Offsets in Unit and Diagnostics count UTF-16 code units, not bytes.
	Source string
	// Threw is set when the parser panicked, as the analyzer's parseString would throw.
	Threw bool
}

// Decode turns file bytes into the text the analyzer parses: a leading byte order
// mark is dropped and each malformed sequence becomes one U+FFFD, like Dart's
// utf8.decode with allowMalformed.
func Decode(data []byte) string {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		data = data[3:]
	}
	ascii := true
	for _, b := range data {
		if b >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return string(data)
	}
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); {
		b := data[i]
		if b < 0x80 {
			out = append(out, b)
			i++
			continue
		}
		var n int
		lo, hi := byte(0x80), byte(0xBF)
		switch {
		case b >= 0xC2 && b <= 0xDF:
			n = 1
		case b == 0xE0:
			n, lo = 2, 0xA0
		case b >= 0xE1 && b <= 0xEC, b == 0xEE, b == 0xEF:
			n = 2
		case b == 0xED:
			n, hi = 2, 0x9F
		case b == 0xF0:
			n, lo = 3, 0x90
		case b >= 0xF1 && b <= 0xF3:
			n = 3
		case b == 0xF4:
			n, hi = 3, 0x8F
		default:
			out = append(out, "�"...)
			i++
			continue
		}
		j := i + 1
		ok := true
		for k := 0; k < n; k++ {
			if j >= len(data) || data[j] < lo || data[j] > hi {
				ok = false
				break
			}
			lo, hi = 0x80, 0xBF
			j++
		}
		if ok {
			out = append(out, data[i:j]...)
		} else {
			out = append(out, "�"...)
		}
		i = j
	}
	return string(out)
}

type flags struct{ fs *features.FeatureSet }

func (f flags) IsExperimentEnabled(flag parser.ExperimentalFlag) bool {
	for _, feature := range features.Features {
		if feature.EnableString == flag.Name() {
			return f.fs.IsEnabled(feature)
		}
	}
	return false
}

func scannerConfiguration(fs *features.FeatureSet, link bool) *scanner.ScannerConfiguration {
	slab := 128
	if link {
		// Link mode retains detached annotation and const initializer tokens
		// across the run, so slab allocation would pin neighboring tokens.
		slab = 0
	}
	return &scanner.ScannerConfiguration{
		EnableTripleShift:   fs.IsEnabled(features.FeatureTriple_shift),
		EnableAugmentations: fs.IsEnabled(features.FeatureAugmentations),
		SplitSurrogates:     true,
		DocCommentsOnly:     link,
		TokenSlabSize:       slab,
	}
}

// ParseString parses a file like the analyzer's parseString with the latest feature set.
func ParseString(data []byte) Result {
	return parseSource(Decode(data), features.Latest())
}

// ParseStringWith parses source text as the analyzer's parseString does with
// FeatureSet.fromEnableFlags2(sdkLanguageVersion: version, flags: flags). The text
// is parsed as given: it must be valid UTF-8, and a byte order mark is not dropped.
func ParseStringWith(source string, version features.Version, flags []string) Result {
	return parseSource(source, features.NewFeatureSet(version, flags))
}

func parseSource(source string, fs *features.FeatureSet) Result {
	return parseWith(source, fs, fs, features.CurrentVersion, parseOptions{scannerErrorsFirst: sdkver.Before(3, 13, 0)}, nil)
}

// ParseFile parses source text like the analyzer's FileState.parseCode: forOverriding is
// the feature set of the file, fs the same restricted to the package language version
// pkg, and a `// @dart` comment restricts forOverriding to its version.
func ParseFile(source string, forOverriding, fs *features.FeatureSet, pkg features.Version) Result {
	return parseWith(source, forOverriding, fs, pkg, parseOptions{}, nil)
}

// ParseLink is ParseFile for linking: declaration-level block function bodies outside
// mixins are empty blocks that keep their async and star keywords and brace tokens.
// Methods with super references and files with scanner errors are parsed in full.
// Doc comments keep only their tokens, and their doc imports when they have any.
func ParseLink(source string, forOverriding, fs *features.FeatureSet, pkg features.Version) Result {
	return parseWith(source, forOverriding, fs, pkg, parseOptions{link: true}, nil)
}

type parseOptions struct {
	link bool // see ParseLink
	// scannerErrorsFirst reports the scanner's errors before parsing, as the analyzer's
	// parseString did before Dart 3.13. Otherwise the parser reports them where it is.
	scannerErrorsFirst bool
}

func parseWith(source string, forOverriding, fs *features.FeatureSet, pkg features.Version, opts parseOptions, api *apiTokens) (res Result) {
	link := opts.link
	res.Source = source
	reporter := diagnostic.NewReporter()
	defer func() {
		res.Diagnostics = reporter.Diagnostics
		if r := recover(); r != nil {
			if os.Getenv("DARTGO_DEBUG") != "" {
				println("panic:", dartStr(r), string(debug.Stack()))
			}
			res.Threw = true
		}
	}()
	var override *features.Version
	changed := func(sc *scanner.Utf8BytesScanner, versionToken *scanner.Token) {
		major, minor := versionToken.Major(), versionToken.Minor()
		if major < 0 || minor < 0 {
			return
		}
		v := features.Version{Major: major, Minor: minor}
		override = &v
		if latest := features.CurrentVersion; v.Compare(latest) > 0 {
			reporter.Report(diagnostic.InvalidLanguageVersionOverrideGreater.WithArguments()(latest.Major, latest.Minor).AtOffset(versionToken.Length(), versionToken.Offset))
			override = nil
		} else {
			fs = forOverriding.RestrictToVersion(v)
			sc.SetConfiguration(scannerConfiguration(fs, link))
		}
	}
	result := scanner.ScanString(source, scannerConfiguration(fs, link), true, changed, false)
	starts := unitLineStarts(result.LineStarts.Slice())
	res.Version = features.LibraryLanguageVersion{Package: pkg, Override: override}
	lineInfo := &ast.LineInfo{LineStarts: starts}
	builder := NewAstBuilder(reporter, "", true, fs, res.Version, lineInfo, nil)
	p := parser.NewParser(builder, flags{fs}, true)
	p.SetSkipDeclarationBodies(link && !result.HasErrors)
	builder.SetParser(p)
	builder.SetAllowNativeClause(true)
	builder.linkDocComments = link
	if api != nil {
		if result.HasErrors {
			return res // no signature
		}
		api.record(result.Tokens)
		p.OnDeclarationBody(api.body)
	}
	tokens := result.Tokens
	for opts.scannerErrorsFirst && tokens.Type == scanner.TokenTypeBadInput {
		translateErrorToken(tokens, func(l *diagnostic.Located) { reporter.Report(l) })
		tokens = tokens.Next
	}
	p.ParseUnit(tokens)
	res.Unit = cast[*ast.CompilationUnit](builder.Pop(nil))
	return res
}

// unitLineStarts is the scanner's line starts without the last, which is its end of
// input. The unit keeps them for the whole run, so they share the scanner's array
// only when it has little spare room.
func unitLineStarts(all []int) []int {
	starts := all[: len(all)-1 : len(all)-1]
	if cap(all) > len(all)+len(all)/8 {
		return slices.Clone(starts)
	}
	return starts
}
