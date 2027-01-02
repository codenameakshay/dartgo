package astbuilder

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Before Dart 3.13, parseString reported scanner errors before parser errors.
func TestParseStringErrorOrder(t *testing.T) {
	t.Cleanup(func() { sdkver.Set("3.14.4") })
	for v, first := range map[string]string{"3.12.2": "expected_token", "3.13.0": "missing_identifier"} {
		sdkver.Set(v)
		got := ParseString([]byte("void main( {\n")).Diagnostics
		if len(got) != 4 || got[0].Code.Name != first {
			t.Errorf("%s: %d errors, first %q, want 4, first %q", v, len(got), got[0].Code.Name, first)
		}
	}
}
