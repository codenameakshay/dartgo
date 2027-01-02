package fixdata

import (
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func setSDK(t *testing.T, v string) {
	t.Helper()
	orig := sdkver.String()
	sdkver.Set(v)
	t.Cleanup(func() { sdkver.Set(orig) })
}

func TestValidateLibraryTransformBefore313(t *testing.T) {
	content := `version: 1
transforms:
  - title: 'Replace lib'
    date: 2026-01-01
    library: 'package:foo/old.dart'
    changes:
      - kind: 'replacedBy'
        newLibrary: 'package:foo/new.dart'
`
	setSDK(t, "3.12.2")
	ds312 := Validate(content, "foo")
	foundUnsupported := false
	for _, d := range ds312 {
		if d.Code.Name == "unsupported_key" && strings.Contains(d.Message, "'library'") {
			foundUnsupported = true
		}
	}
	if !foundUnsupported {
		t.Fatalf("3.12.2: expected unsupported_key for 'library', got %+v", ds312)
	}

	setSDK(t, "3.13.7")
	ds313 := Validate(content, "foo")
	if len(ds313) != 0 {
		t.Fatalf("3.13.7: expected valid library transform with no diagnostics, got %+v", ds313)
	}
}

func TestValidateMissingTitleContinuesBefore313(t *testing.T) {
	content := `version: 1
transforms:
  - date: 2026-01-01
    element: 123
    changes: []
`
	setSDK(t, "3.12.2")
	ds312 := Validate(content, "foo")
	foundInvalidElement := false
	for _, d := range ds312 {
		if d.Code.Name == "invalid_value" && strings.Contains(d.Message, "'element'") {
			foundInvalidElement = true
		}
	}
	if !foundInvalidElement {
		t.Fatalf("3.12.2: expected invalid_value for 'element' even when title is missing, got %+v", ds312)
	}

	setSDK(t, "3.13.7")
	ds313 := Validate(content, "foo")
	for _, d := range ds313 {
		if d.Code.Name == "invalid_value" && strings.Contains(d.Message, "'element'") {
			t.Fatalf("3.13.7: expected early return before validating 'element', got %+v", ds313)
		}
	}
}
