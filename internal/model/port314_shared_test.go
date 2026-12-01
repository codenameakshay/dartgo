package model

import (
	"github.com/codenameakshay/dartgo/internal/features"
	"testing"
)

func TestDart314ModelFeatures(t *testing.T) {
	for _, test := range []struct {
		feature Feature
		name    string
	}{
		{Feature_promotion_chain_intersection_join, "promotion-chain-intersection-join"},
		{Feature_receiver_type_inference, "receiver-type-inference"},
		{Feature_single_combinators, "single-combinators"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, flags := range [][]string{nil, {test.name}, {test.name, "no-" + test.name}} {
				syntax := features.NewFeatureSet(features.CurrentVersion, flags)
				set := NewLibraryElementImpl(nil, nil, "", 0, 0, NewFeatureSetFromSyntax(syntax)).FeatureSet()
				want := len(flags) == 1
				if set.IsEnabled(test.feature) != want {
					t.Fatalf("flags=%v enabled=%v", flags, !want)
				}
				if NewFeatureSet_latestLanguageVersion(flags).IsEnabled(test.feature) != want {
					t.Fatalf("latest flags=%v", flags)
				}
				restricted := NewFeatureSetFromSyntax(syntax.RestrictToVersion(features.Version{Major: 3, Minor: 13}))
				if restricted.IsEnabled(test.feature) {
					t.Fatal("unreleased experiment survived language version restriction")
				}
			}
		})
	}
}

func TestDifferentGetterAndSetterInferenceError(t *testing.T) {
	e := NewTopLevelInferenceErrorDifferentGetterAndSetterTypes("int", "String")
	if e.GetterType() != "int" || e.SetterType() != "String" {
		t.Fatal(e)
	}
	for _, test := range []struct {
		other any
		equal bool
	}{
		{NewTopLevelInferenceErrorDifferentGetterAndSetterTypes("int", "String"), true},
		{NewTopLevelInferenceErrorDifferentGetterAndSetterTypes("String", "int"), false},
		{NewTopLevelInferenceErrorDifferentGetterAndSetterTypes("int", "int"), false},
		{NewTopLevelInferenceErrorDifferentGetterAndSetterTypes("String", "String"), false},
		{NewTopLevelInferenceErrorNoCombinedSuperSignature("int, String"), false},
		{nil, false},
	} {
		if e.Equal(test.other) != test.equal {
			t.Errorf("Equal(%v) != %v", test.other, test.equal)
		}
	}
}

func TestModelFeatureIDsAreDistinct(t *testing.T) {
	seen := map[Feature]bool{}
	for _, f := range []Feature{
		Feature_class_modifiers, Feature_nonfunction_type_aliases, Feature_records, Feature_wildcard_variables,
		Feature_inference_update_2, Feature_primary_constructors,
		Feature_private_named_parameters, Feature_generic_metadata, Feature_inference_using_bounds,
		Feature_constructor_tearoffs, Feature_enhanced_enums, Feature_inference_update_1, Feature_inference_update_3,
		Feature_inference_update_4, Feature_patterns, Feature_sound_flow_analysis, Feature_static_extensions, Feature_this_promotion,
		Feature_augmentations, Feature_getter_setter_error, Feature_super_parameters, Feature_variance,
		Feature_promotion_chain_intersection_join, Feature_receiver_type_inference, Feature_single_combinators,
	} {
		if seen[f] {
			t.Fatalf("duplicate feature ID %d", f)
		}
		seen[f] = true
		if _, ok := syntaxFeatures[f]; !ok {
			t.Errorf("missing feature ID %d", f)
		}
	}
}
