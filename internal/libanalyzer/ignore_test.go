package libanalyzer

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
)

func TestIgnoreInfo(t *testing.T) {
	src := "// ignore_for_file: unused_import, type=lint\n" +
		"int a = 0; // ignore: dead_code\n" +
		"// ignore: UNUSED_LOCAL_VARIABLE, unused_local_variable, plugin/x trailing words\n" +
		"int b = 0;\n"
	fs := features.Latest()
	res := astbuilder.ParseFile(src, fs, fs, features.CurrentVersion)
	info := NewIgnoreInfo(res.Unit, res.Source)
	if len(info.ForFile) != 2 || info.ForFile[1].Kind != IgnoredType || info.ForFile[1].Name != "lint" {
		t.Fatalf("for file: %+v", info.ForFile)
	}
	if got := info.OnLine[2]; len(got) != 1 || got[0].Name != "dead_code" {
		t.Errorf("line 2: %+v", got)
	}
	line4 := info.OnLine[4]
	if len(line4) != 4 || line4[0].Name != "unused_local_variable" || line4[2].PluginName == nil || line4[3].Kind != IgnoredComment {
		t.Fatalf("line 4: %+v", line4)
	}
	r := diagnostic.NewReporter()
	validateIgnores(r, info, nil)
	if len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != diagnostic.DuplicateIgnore.DiagnosticCode() {
		t.Errorf("validator: %+v", r.Diagnostics)
	}
	b := &diagnostic.Diagnostic{Code: diagnostic.UnusedLocalVariable.DiagnosticCode(), Offset: len(src) - 3}
	if !info.Ignored(b) {
		t.Error("unused_local_variable on line 4 is not ignored")
	}
}
