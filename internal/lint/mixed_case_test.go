package lint

import "testing"

func TestMixedCaseRuleNames(t *testing.T) {
	for _, n := range []string{"prefer_iterable_whereType", "prefer_for_elements_to_map_fromIterable", "no_runtimeType_toString"} {
		if !Ported(n) {
			t.Errorf("%s is not found by its analysis_options name", n)
		}
	}
	for _, n := range []string{"always_require_non_null_named_parameters", "avoid_returning_null", "package_api_docs"} {
		if !Ported(n) {
			t.Errorf("removed rule %s must not hand off", n)
		}
	}
}
