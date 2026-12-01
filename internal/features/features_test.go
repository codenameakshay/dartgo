package features

import "testing"

func TestDart314ExperimentsRemainOptIn(t *testing.T) {
	if CurrentVersion.Major != 3 || CurrentVersion.Minor != 14 {
		t.Fatalf("SDK version = %v", CurrentVersion)
	}
	for _, feature := range []*Feature{FeaturePromotion_chain_intersection_join, FeatureReceiver_type_inference, FeatureSingle_combinators} {
		if Latest().IsEnabled(feature) {
			t.Errorf("%s enabled by default", feature.EnableString)
		}
		if !NewFeatureSet(CurrentVersion, []string{feature.EnableString}).IsEnabled(feature) {
			t.Errorf("%s not enabled explicitly", feature.EnableString)
		}
	}
}
