package constant

import (
	"testing"

	. "github.com/codenameakshay/dartgo/internal/model"
)

var _ DartObjectImpl = CDartObjectImpl(nil)

func TestDoubleToString(t *testing.T) {
	for in, want := range map[float64]string{1: "1.0", 1.5: "1.5", 1e21: "1e+21", 1e20: "100000000000000000000.0", 1.5e-7: "1.5e-7", 0.000001: "0.000001", -2: "-2.0"} {
		if got := DoubleToString(in); got != want {
			t.Errorf("DoubleToString(%v) = %q, want %q", in, got, want)
		}
	}
}
