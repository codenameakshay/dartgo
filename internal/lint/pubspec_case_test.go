package lint

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/project"
)

func TestPubspecRuleLookupIgnoresCase(t *testing.T) {
	if !IsPubspecRule("PACKAGE_NAMES") {
		t.Fatal("manifest rule not recognized")
	}
	root, err := project.ParseYAMLNode("name: BadName\n")
	if err != nil {
		t.Fatal(err)
	}
	report := diagnostic.NewReporter()
	Pubspec(root, []string{"PACKAGE_NAMES"}, report)
	if len(report.Diagnostics) != 1 {
		t.Fatalf("got %v, want package_names", report.Diagnostics)
	}
}
