package libanalyzer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/project"
)

func TestDocImportDirectiveInputs314(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		part         bool
		count        int
	}{
		{"library first", "/// @docImport 'missing.dart';\nlibrary;\n/// @docImport 'present.dart';\nlibrary;", false, 1},
		{"library second", "/// @docImport 'present.dart';\nlibrary;\n/// @docImport 'missing.dart';\nlibrary;", false, 0},
		{"part uri", "/// @docImport 'missing.dart';\npart of 'main.dart';", true, 1},
		{"part name", "/// @docImport 'missing.dart';\npart of main;", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, text := range map[string]string{"main.dart": "library main; part 'part.dart';", "part.dart": tc.source, "present.dart": "library;"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
			}
			g := libgraph.New(libgraph.NewContext(project.Locate(dir)[0], "", nil))
			path := filepath.Join(dir, "part.dart")
			if !tc.part {
				path = filepath.Join(dir, "main.dart")
				if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			g.Discover([]string{path})
			state := g.Add(path)
			fs := features.Latest()
			unit := astbuilder.ParseFile(tc.source, fs, fs, features.CurrentVersion).Unit
			file := NewFile(state, tc.source, unit, nil)
			lib := &Library{Files: []*File{file}}
			if tc.part {
				lib.Files = []*File{{State: &libgraph.File{Features: features.NewFeatureSet(features.CurrentVersion, []string{"enhanced-parts"})}}, file}
			}
			reportDirectiveDiagnostics(lib, file, map[*libgraph.File]bool{}, func(*libgraph.File) {})
			count := 0
			for _, d := range file.Reporter.Listener.Diagnostics {
				if d.Code == diagnostic.UriDoesNotExistInDocImport.DiagnosticCode() {
					count++
				}
			}
			if count != tc.count {
				t.Fatalf("missing doc import diagnostics = %d, want %d (kind=%v docs=%v diagnostics=%v)", count, tc.count, state.Kind, state.DocImports, file.Reporter.Listener.Diagnostics)
			}
		})
	}
}
