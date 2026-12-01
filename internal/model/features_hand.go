package model

import "github.com/codenameakshay/dartgo/internal/features"

const (
	Feature_promotion_chain_intersection_join Feature = iota + 500
	Feature_receiver_type_inference
	Feature_single_combinators
)

// NewFeatureSetFromSyntax preserves a library's language version and explicit
// experiment flags when exposing its syntax feature set to semantic consumers.
func NewFeatureSetFromSyntax(set *features.FeatureSet) FeatureSet {
	return syntaxFeatureSet{set}
}

type syntaxFeatureSet struct{ set *features.FeatureSet }

func (s syntaxFeatureSet) IsEnabled(f Feature) bool {
	feature, ok := syntaxFeatures[f]
	if !ok {
		panic("model: unmapped feature")
	}
	return s.set.IsEnabled(feature)
}

var syntaxFeatures = map[Feature]*features.Feature{
	Feature_augmentations:                     features.FeatureAugmentations,
	Feature_getter_setter_error:               features.FeatureGetter_setter_error,
	Feature_super_parameters:                  features.FeatureSuper_parameters,
	Feature_variance:                          features.FeatureVariance,
	Feature_class_modifiers:                   features.FeatureClass_modifiers,
	Feature_constructor_tearoffs:              features.FeatureConstructor_tearoffs,
	Feature_enhanced_enums:                    features.FeatureEnhanced_enums,
	Feature_generic_metadata:                  features.FeatureGeneric_metadata,
	Feature_inference_update_1:                features.FeatureInference_update_1,
	Feature_inference_update_2:                features.FeatureInference_update_2,
	Feature_inference_update_3:                features.FeatureInference_update_3,
	Feature_inference_update_4:                features.FeatureInference_update_4,
	Feature_inference_using_bounds:            features.FeatureInference_using_bounds,
	Feature_nonfunction_type_aliases:          features.FeatureNonfunction_type_aliases,
	Feature_patterns:                          features.FeaturePatterns,
	Feature_primary_constructors:              features.FeaturePrimary_constructors,
	Feature_private_named_parameters:          features.FeaturePrivate_named_parameters,
	Feature_records:                           features.FeatureRecords,
	Feature_sound_flow_analysis:               features.FeatureSound_flow_analysis,
	Feature_static_extensions:                 features.FeatureStatic_extensions,
	Feature_this_promotion:                    features.FeatureThis_promotion,
	Feature_wildcard_variables:                features.FeatureWildcard_variables,
	Feature_promotion_chain_intersection_join: features.FeaturePromotion_chain_intersection_join,
	Feature_receiver_type_inference:           features.FeatureReceiver_type_inference,
	Feature_single_combinators:                features.FeatureSingle_combinators,
}
