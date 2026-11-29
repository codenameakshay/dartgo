package lint

import "testing"

func TestMixedCaseRuleNames(t *testing.T) {
	for _, n := range []string{"prefer_iterable_whereType", "prefer_for_elements_to_map_fromIterable", "no_runtimeType_toString"} {
		if !Ported(n) {
			t.Errorf("%s is not found by its analysis_options name", n)
		}
	}
}
