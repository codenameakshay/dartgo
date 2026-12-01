package libgraph

import (
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/project"
)

// fullRead is the reference: the directives from the full parse.
func fullRead(src []byte) (*Unlinked, *features.Version) {
	fs := features.Latest()
	return fullDirectives(src, fs, fs.RestrictToVersion(features.CurrentVersion), project.Version{Major: features.CurrentVersion.Major, Minor: features.CurrentVersion.Minor})
}

func leanFor(src []byte) (*Unlinked, *features.Version, string) {
	fs := features.Latest()
	return leanRead(src, fs, fs.RestrictToVersion(features.CurrentVersion), features.CurrentVersion)
}

func dump(u *Unlinked) string {
	var b strings.Builder
	str := func(p *string) string {
		if p == nil {
			return "<nil>"
		}
		return fmt.Sprintf("%q", *p)
	}
	dirs := func(name string, ds []Directive) {
		for _, d := range ds {
			fmt.Fprintf(&b, "%s @%d %s", name, d.Offset, str(d.URI))
			for _, c := range d.Configs {
				fmt.Fprintf(&b, " if(%q=%q %s)", c.Name, c.Value, str(c.URI))
			}
			if d.Prefix != nil {
				fmt.Fprintf(&b, " as %s deferred=%v", str(d.Prefix.Name), d.Prefix.Deferred)
			}
			for _, c := range d.Combinators {
				fmt.Fprintf(&b, " show=%v%q", c.Show, c.Names)
			}
			b.WriteString("\n")
		}
	}
	fmt.Fprintf(&b, "lib=%v %s core=%v\n", u.HasLibrary, str(u.LibraryName), u.HasDartCoreImport)
	fmt.Fprintf(&b, "partofname=%v %q partofuri=%v %s\n", u.HasPartOfName, u.PartOfName, u.HasPartOfURI, str(u.PartOfURI))
	dirs("import", u.Imports)
	dirs("export", u.Exports)
	dirs("part", u.Parts)
	dirs("libdoc", u.LibraryDocs)
	dirs("partofnamedoc", u.PartOfNameDocs)
	dirs("partofuridoc", u.PartOfURIDocs)
	return b.String()
}

func TestLeanMatchesFull(t *testing.T) {
	cases := map[string]string{
		"empty":        "",
		"plain":        "import 'a.dart';\nexport 'b.dart' show X, Y hide Z;\npart 'c.dart';\nclass A {}\n",
		"library":      "library a.b.c;\nimport 'dart:core' as core;\nimport 'x.dart' deferred as x show A;\n",
		"unnamed":      "library;\nimport 'x.dart';\n",
		"partofname":   "part of a.b;\n",
		"partofuri":    "part of 'a.dart';\nclass A {}\n",
		"conditional":  "import 'a.dart' if (dart.library.io) 'b.dart' if (flag == 'x') \"c.dart\";\n",
		"annotated":    "@Deprecated('import \"x\";')\nlibrary a;\n@pragma('a') import 'x.dart';\n",
		"script":       "#!/usr/bin/env dart\n// @dart=2.12\nimport 'a.dart';\n",
		"version":      "// @dart = 2.9\nimport 'a.dart';\n",
		"escape":       "import 'a\\x41.dart';\nimport r'b\\n.dart';\nimport '''c.dart''';\n",
		"nonascii":     "import 'ü😀.dart'; part 'é.dart';\n",
		"bom":          "\xEF\xBB\xBFimport 'a.dart';\n",
		"crlf":         "import 'a.dart';\r\nimport 'b.dart';\r\nclass A {}\r\n",
		"late":         "import 'a.dart';\nclass A {}\npart 'b.dart';\n",
		"missingsemi":  "import 'a.dart'\nclass A {}\n",
		"interpolated": "import 'a${b}.dart';\n",
		"adjacent":     "import 'a' 'b.dart';\n",
		"docimport":    "/// @docImport 'a.dart'\n/// @docImport 'b.dart' as b show X;\n@Foo()\nlibrary;\nimport 'x.dart';\n",
		"docpartof":    "/** @docImport 'a.dart' */\npart of 'p.dart';\n",
		"docclass":     "import 'x.dart';\n/// @docImport 'a.dart'\nclass A {}\n",
		"docfenced":    "/// ```\n/// @docImport 'a.dart'\n/// ```\nlibrary a;\n",
		"docmeta":      "/// @docImport 'a.dart'\n@A() @B(1)\nlibrary a;\n",
		"docmeta2":     "@A() /// @docImport 'a.dart'\n@B(1)\nlibrary a;\n",
		"stray":        "import 'a.dart';;\nimport 'b.dart';\n",
		"declfirst":    "class A {}\nimport 'a.dart';\n",
		"dupe":         "library a; library b;\npart of c; part of 'd';\n",
		"commented":    "import 'a.dart';\n// import 'b.dart';\n/* part 'c.dart'; */\nclass A { String s = 'import x'; }\n",
		"augment":      "augment library 'a.dart';\nimport 'b.dart';\n",
	}
	names := make([]string, 0, len(cases))
	for name := range cases {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		src := []byte(cases[name])
		want, wantV := fullRead(src)
		got, gotV, why := leanFor(src)
		if why == leanOK && (dump(got) != dump(want) || !reflect.DeepEqual(gotV, wantV)) {
			t.Errorf("%s: lean accepted a different result\nlean:\n%s\nfull:\n%s", name, dump(got), dump(want))
		}
		if why != leanOK && !reflect.DeepEqual(gotV, wantV) && name != "interpolated" {
			t.Errorf("%s: override differs on fallback: %v vs %v", name, gotV, wantV)
		}
		t.Logf("%s: %q", name, why)
	}
}

func TestLeanResultsSurviveBufferReuse(t *testing.T) {
	sources := []string{
		"// @dart=3.9\n/// @docImport 'doc.dart' if (flag == 'yes') 'alt_doc.dart' as doc show Doc hide Private;\n@Annotation()\nlibrary owned;\n" +
			"import 'dart:core' as core;\nimport r'primary.dart' if (feature == 'on') 'conditional.dart' deferred as pref show Public, API hide Private;\n" +
			"export 'export.dart' if (feature.flag) 'alt_export.dart' show Exported;\npart 'part.dart';\n",
		"/**\n * @docImport 'named_doc.dart' as named show Name;\n */\npart of owned;\n",
		"/// @docImport 'uri_doc.dart' as uri hide Hidden;\npart of 'owner.dart';\n",
	}
	type result struct {
		got, want   *Unlinked
		gotV, wantV *features.Version
	}
	buf := make([]byte, 1024)
	var results []result
	for _, source := range sources {
		data := buf[:copy(buf, source)]
		got, gotV, why := leanFor(data)
		if why != leanOK {
			t.Fatalf("fixture did not use the lean path: %s", why)
		}
		want, wantV := fullRead([]byte(source))
		results = append(results, result{got, want, gotV, wantV})
	}
	if len(results[0].want.LibraryDocs) != 1 || len(results[1].want.PartOfNameDocs) != 1 || len(results[2].want.PartOfURIDocs) != 1 {
		t.Fatalf("fixtures must exercise each doc import location: %d, %d, %d", len(results[0].want.LibraryDocs), len(results[1].want.PartOfNameDocs), len(results[2].want.PartOfURIDocs))
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for range 100 {
			for i := range buf {
				buf[i] = 'Z'
			}
		}
	}()
	close(start)
	check := func() {
		for i, r := range results {
			if !reflect.DeepEqual(r.got, r.want) || !reflect.DeepEqual(r.gotV, r.wantV) {
				t.Errorf("source %d changed after buffer reuse\nlean:\n%s\nfull:\n%s", i, dump(r.got), dump(r.want))
			}
		}
	}
	for range 20 {
		check()
	}
	wg.Wait()
	check()
}

func TestLeanFallsBackForLateDirectives(t *testing.T) {
	for _, source := range []string{
		"class A {} @marker import 'a.dart';",
		"class A {} @marker export 'a.dart';",
		"class A {} augment part 'a.dart';",
		"class A {} import\f'a.dart';",
		"class A {} import missing;",
	} {
		want, _ := fullRead([]byte(source))
		if len(want.Imports)+len(want.Exports)+len(want.Parts) == 0 {
			t.Errorf("reference did not find a directive in %q", source)
			continue
		}
		if _, _, why := leanFor([]byte(source)); why == leanOK {
			t.Errorf("lean accepted %q without the late directive", source)
		}
	}
}

func TestLeanIgnoresDirectiveTextInCommentsAndStrings(t *testing.T) {
	source := "class A {}\n/* example:\nimport 'example.dart';\n*/\nconst example = '''\nexport 'example.dart';\n''';\n"
	if _, _, why := leanFor([]byte(source)); why != leanOK {
		t.Fatalf("lean fell back for comment or string text: %s", why)
	}
}

func dartFiles(roots []string) []string {
	var out []string
	for _, root := range roots {
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(path, ".dart") {
				out = append(out, path)
			}
			return nil
		})
	}
	sort.Strings(out)
	return out
}

func pick(h func(string) uint32, key string, n int) int {
	if n == 0 {
		return 0
	}
	return int(h(key) % uint32(n))
}

func hash32(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

var directiveLine = regexp.MustCompile(`(?m)^(import|export|part|library)\b`)

// regionEnd is the end of the line of the last directive written at a line start.
func regionEnd(src string) int {
	m := directiveLine.FindAllStringIndex(src, -1)
	if len(m) == 0 {
		return min(len(src), 200)
	}
	i := m[len(m)-1][1]
	if j := strings.IndexByte(src[i:], '\n'); j >= 0 {
		return i + j
	}
	return len(src)
}

func damages(src string, key string) map[string]string {
	end := regionEnd(src)
	region := src[:end]
	out := map[string]string{}
	out["truncate"] = src[:pick(hash32, key+"t", end+1)]
	nth := func(sub string, k string) int {
		var idx []int
		for i := 0; i < len(region); i++ {
			if strings.HasPrefix(region[i:], sub) {
				idx = append(idx, i)
			}
		}
		if len(idx) == 0 {
			return -1
		}
		return idx[pick(hash32, key+k, len(idx))]
	}
	if i := nth("'", "q"); i >= 0 {
		out["quote"] = src[:i] + src[i+1:]
	}
	if i := nth(";", "s"); i >= 0 {
		out["semicolon"] = src[:i] + src[i+1:]
	}
	swaps := [][2]string{{"import", "export"}, {"part", "library"}, {"export", "part"}, {"library", "import"}, {"show", "hide"}, {"as", "show"}, {"deferred", "export"}}
	sw := swaps[pick(hash32, key+"w", len(swaps))]
	if i := nth(sw[0], "w"); i >= 0 {
		out["swap"] = src[:i] + sw[1] + src[i+len(sw[0]):]
	}
	junk := []string{"}", "{ @@ ", ") ", ";;", "class", "'x' ", "if (", "as ", "show ,", "\"", "${", "\\", "#!", "//@dart=2.1\n"}
	j := junk[pick(hash32, key+"j", len(junk))]
	at := pick(hash32, key+"p", end+1)
	out["junk"] = src[:at] + j + src[at:]
	if i := nth(")", "c"); i >= 0 {
		out["paren"] = src[:i] + src[i+1:]
	}
	return out
}

// TestLeanDamage damages the directive region of real files and requires that every
// result the lean path accepts equals the full parse. DARTGO_LEAN_CORPUS is a
// colon-separated list of directories, testdata/project when unset; tool/lean-damage.sh
// runs it on large real projects.
func TestLeanDamage(t *testing.T) {
	roots := filepath.SplitList(os.Getenv("DARTGO_LEAN_CORPUS"))
	if len(roots) == 0 || roots[0] == "" {
		roots = []string{"../../testdata/project"}
	}
	files := dartFiles(roots)
	limit := 300
	if len(files) < limit {
		limit = len(files)
	}
	stride := max(1, len(files)/limit)
	var variants, accepted, rejected, unnecessary int
	reasons := map[string]int{}
	for n := 0; n < limit; n++ {
		path := files[n*stride]
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		src := string(data)
		all := map[string]string{"intact": src}
		for k, v := range damages(src, path) {
			all[k] = v
		}
		kinds := make([]string, 0, len(all))
		for k := range all {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		for _, kind := range kinds {
			b := []byte(all[kind])
			if !validUTF8(b) {
				continue
			}
			variants++
			want, wantV := fullRead(b)
			got, gotV, why := leanFor(b)
			same := dump(got) == dump(want) && reflect.DeepEqual(gotV, wantV)
			if why == leanOK {
				accepted++
				if !same {
					t.Errorf("%s [%s]: lean accepted a different result\nlean:\n%s\nfull:\n%s", path, kind, dump(got), dump(want))
				}
				continue
			}
			rejected++
			reasons[why]++
			if kind == "intact" {
				t.Logf("intact file fell back (%s, full parse differs: %v): %s", why, !same, path)
			}
			if same {
				unnecessary++
				reasons["(unneeded) "+why]++
			}
		}
	}
	t.Logf("%d files, %d variants: %d accepted, %d fell back, %d of those would have matched anyway", limit, variants, accepted, rejected, unnecessary)
	for k, v := range reasons {
		t.Logf("  %-40s %d", k, v)
	}
}

func validUTF8(b []byte) bool { return strings.ToValidUTF8(string(b), "") == string(b) }

func TestLateDirectiveSkipsCommentLines(t *testing.T) {
	fs := features.Latest()
	for _, c := range []struct {
		rest string
		want bool
	}{
		{"\nclass A {}\n// import 'x.dart';\n/// part of the library\n", false},
		{"\nclass A {}\n/*\n * import 'x.dart';\n */\n", false},
		{"\nclass A {}\n/* note\n */ import 'x.dart';\n", true},
		{"\nclass A {}\nimport 'x.dart';\n", true},
		{"\nclass A {}\n@deprecated\nimport 'x.dart';\n", true},
		{"\nclass A {}\nimport ;\n", true},
		{"\nclass A { void f() { import 'x.dart'; } }\n", false},
		{"\nvoid f({String? library}) => g(library: library, part: 1);\n", false},
		{"\nclass A { // import\n", true},
		{"\nfinal x = a.import;\nclass B {}\n", false},
		{"\nlibrary foo;\n", true},
		{"\npart of 'a.dart';\n", true},
	} {
		if got := lateDirective(c.rest, fs); got != c.want {
			t.Errorf("lateDirective(%q) = %v, want %v", c.rest, got, c.want)
		}
	}
}

func TestFirstLibraryDocImports314(t *testing.T) {
	for _, source := range []string{
		"/// @docImport 'first.dart';\nlibrary;\n/// @docImport 'second.dart';\nlibrary;",
		"library;\n/// @docImport 'second.dart';\nlibrary;",
	} {
		full, _ := fullRead([]byte(source))
		lean, _, _ := leanFor([]byte(source))
		for name, u := range map[string]*Unlinked{"full": full, "lean": lean} {
			if strings.HasPrefix(source, "library;") {
				if len(u.LibraryDocs) != 0 {
					t.Errorf("%s: second library supplied doc imports", name)
				}
			} else if len(u.LibraryDocs) != 1 || u.LibraryDocs[0].URI == nil || *u.LibraryDocs[0].URI != "first.dart" {
				t.Errorf("%s: did not select first library docs", name)
			}
		}
	}
}
