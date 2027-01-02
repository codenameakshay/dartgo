package diagnostic

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func TestMissingDependencyTextBefore312(t *testing.T) {
	orig := sdkver.String()
	t.Cleanup(func() { sdkver.Set(orig) })

	sdkver.Set("3.11.1")
	p, c := MissingDependency.texts()
	if p != "Missing a dependency on imported package '{0}'." || c != "Try adding {0}." {
		t.Fatalf("3.11.1: got (%q, %q)", p, c)
	}

	sdkver.Set("3.12.2")
	p, c = MissingDependency.texts()
	if p != "Missing a dependency on imported {0}." || c != "Try adding {1}." {
		t.Fatalf("3.12.2: got (%q, %q)", p, c)
	}
}

func TestPluginsInInnerOptionsFormatting(t *testing.T) {
	r := NewReporter()
	d := r.Report(NewLocatable(PluginsInInnerOptions, []any{"/proj"}, nil).AtOffset(3, 0))
	if d.Code.Name != "plugins_in_inner_options" || d.Correction != "Try specifying plugins in an analysis options file at '/proj'." {
		t.Fatalf("unexpected diagnostic: %+v", d)
	}
}
