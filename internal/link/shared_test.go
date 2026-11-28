package link

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
)

func TestSharedRespectsDirectiveTargetsOutsideCycles(t *testing.T) {
	sdk := testSDK(t)
	dir := t.TempDir()
	write := func(name, source string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("pubspec.yaml", "name: app\n")
	path := write("lib/app.dart", "import 'package:dep/part.dart';\nexport 'package:dep/part.dart';\npart 'package:dep/not_part.dart';\n")
	for _, vendor := range []string{"first", "second"} {
		write(vendor+"/lib/part.dart", "part of 'owner.dart';\n")
		write(vendor+"/lib/not_part.dart", "class NotPart {}\n")
	}
	shared := NewShared()
	for _, vendor := range []string{"first", "second"} {
		write(".dart_tool/package_config.json", fmt.Sprintf(`{"configVersion":2,"packages":[{"name":"app","rootUri":"..","packageUri":"lib/"},{"name":"dep","rootUri":"../%s","packageUri":"lib/"}]}`, vendor))
		g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], sdk, nil))
		g.Discover([]string{path})
		file := g.Add(path)
		g.ComputeCycles([]*libgraph.File{file})
		res, err := shared.Link(g, parseLink)
		if err != nil {
			t.Fatal(err)
		}
		fragment := res.Libraries[file.URIString()].FirstFragment().(model.LibraryFragmentImpl)
		directives := []struct {
			name string
			uri  model.DirectiveUri
			file string
		}{
			{"import", fragment.LibraryImports()[0].Uri(), "part.dart"},
			{"export", fragment.LibraryExports()[0].Uri(), "part.dart"},
			{"part", fragment.Parts()[0].Uri(), "not_part.dart"},
		}
		for _, d := range directives {
			source := d.uri.(model.DirectiveUriWithSource).Source()
			if want := filepath.Join(dir, vendor, "lib", d.file); source.FullName() != want {
				t.Errorf("%s source = %q, want %q", d.name, source.FullName(), want)
			}
		}
	}
}
