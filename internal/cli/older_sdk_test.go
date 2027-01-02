package cli

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func TestRecoveryDiffers(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	file := func(codes ...*diagnostic.Code) *diagsFile {
		r := &diagsFile{}
		for _, c := range codes {
			r.diagnostics = append(r.diagnostics, &diagnostic.Diagnostic{Code: c})
		}
		return r
	}
	differs := file(diagnostic.UnusedImport.DiagnosticCode(), diagnostic.InvalidReferenceToThis.DiagnosticCode())
	same := file(diagnostic.UnusedImport.DiagnosticCode(), diagnostic.InvalidAssignment.DiagnosticCode())
	for _, c := range []struct {
		sdk  string
		file *diagsFile
		want string
	}{
		{"3.14.4", differs, ""},
		{"3.13.7", differs, "invalid_reference_to_this"},
		{"3.11.0", differs, "invalid_reference_to_this"},
		{"3.11.0", same, ""},
	} {
		sdkver.Set(c.sdk)
		if got := recoveryDiffers(c.file); got != c.want {
			t.Errorf("%s: %q, want %q", c.sdk, got, c.want)
		}
	}
}
