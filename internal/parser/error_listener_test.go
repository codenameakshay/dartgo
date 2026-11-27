package parser

import (
	"slices"
	"testing"

	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type errorListenerTestFeatures struct{}

func (errorListenerTestFeatures) IsExperimentEnabled(flag ExperimentalFlag) bool {
	return flag.IsEnabledByDefault()
}

func TestParserErrorListenersReportScannerAndStatementErrors(t *testing.T) {
	features := errorListenerTestFeatures{}
	for _, delegate := range []bool{false, true} {
		result := scanner.Scan([]byte("void f() sync* { return 1; } /*"), BuildScannerConfiguration(features), true, nil, false)
		collector := &ErrorCollectingListener{}
		var listener Listener = collector
		if delegate {
			listener = NewErrorDelegationListener(collector)
		}
		NewParser(listener, features, true).ParseUnit(result.Tokens)
		location := NewParser(&NopListener{}, features, true).SkipErrorTokens(result.Tokens)
		listener.HandleUnescapeError(diag.InvalidHexEscape, location, 2, 2)
		listener.HandleExperimentNotEnabled(ExperimentalFlagAugmentations, location, location)
		var got []string
		for _, err := range collector.RecoverableErrors {
			got = append(got, err.Message.Code.Name)
		}
		want := []string{"GeneratorReturnsValue", "UnterminatedComment", "InvalidHexEscape", getExperimentNotEnabledMessage(ExperimentalFlagAugmentations).Code.Name}
		if !slices.Equal(got, want) {
			t.Errorf("delegate=%t: got %v, want %v", delegate, got, want)
		}
	}
}
