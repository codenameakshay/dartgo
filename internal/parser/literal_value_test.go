package parser

import (
	"fmt"
	"math"
	"testing"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

func TestIntegerLiteralValues(t *testing.T) {
	for _, tc := range []struct {
		text          string
		hasSeparators bool
		want          string
	}{
		{"0008", false, "8"},
		{"0123", false, "123"},
		{"9_223_372_036_854_775_807", true, "9223372036854775807"},
		{"9223372036854775808", false, ""},
		{"0xFFFF_FFFF_FFFF_FFFF", true, "-1"},
		{"0x10000000000000000", false, ""},
		{"0b10", false, ""},
		{"1_000", false, ""},
	} {
		token := scanner.NewSyntheticStringToken(scanner.TokenTypeInt, tc.text, 0, len(tc.text))
		got := ""
		if value := IntFromToken(token, tc.hasSeparators); value != nil {
			got = fmt.Sprint(*value)
		}
		if got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestDoubleLiteralValues(t *testing.T) {
	for _, tc := range []struct {
		text string
		want float64
	}{
		{"1_2.3_4e+2", 1234},
		{"1e999", math.Inf(1)},
		{"1e-999", 0},
	} {
		token := scanner.NewSyntheticStringToken(scanner.TokenTypeDouble, tc.text, 0, len(tc.text))
		if got, err := DoubleFromToken(token, true); err != nil || got != tc.want {
			t.Errorf("%q: got %v, %v; want %v", tc.text, got, err, tc.want)
		}
	}
}
