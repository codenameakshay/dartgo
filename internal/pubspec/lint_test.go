package pubspec

import (
	"slices"
	"testing"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
)

func TestValidateWithLints(t *testing.T) {
	content := "name: Bad_Package\n" +
		"homepage: http://example.com/\n" +
		"# ignore: secure_pubspec_urls\n" +
		"repository: git://example.com/\n"
	got := ValidateWithLints("pubspec.yaml", content, []string{"package_names", "secure_pubspec_urls"})
	if len(got) != 2 {
		t.Fatalf("want two lints, got %v", got)
	}
	var names []string
	for _, d := range got {
		if d.Code.Type != diagnostic.TypeLint {
			t.Fatalf("not a lint: %+v", d)
		}
		names = append(names, d.Code.Name)
	}
	if !slices.Equal(names, []string{"package_names", "secure_pubspec_urls"}) ||
		got[0].Offset != 6 || got[1].Offset != 28 {
		t.Fatalf("unexpected lint names or positions: %v, %d, %d", names, got[0].Offset, got[1].Offset)
	}
	if got := Validate("pubspec.yaml", content); len(got) != 0 {
		t.Fatalf("disabled lints: %v", got)
	}
}
