package pubspec

import (
	"path/filepath"
	"testing"
)

func TestValidateIgnoreComments(t *testing.T) {
	content := `name: sample
# ignore_for_file: DEPRECATED_FIELD
author: somebody
flutter:
  assets:
    - missing_first.png # ignore: unused_other, ASSET_DOES_NOT_EXIST
    # ignore: asset_does_not_exist
    - missing_second.png
    - report_this.png
`
	ds := Validate(filepath.Join(t.TempDir(), "pubspec.yaml"), content)
	if len(ds) != 1 || ds[0].Code.Name != "asset_does_not_exist" ||
		ds[0].Message != "The asset file 'report_this.png' doesn't exist." {
		t.Fatalf("expected one unsuppressed asset warning, got %+v", ds)
	}
}
