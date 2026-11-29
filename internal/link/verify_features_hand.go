package link

import (
	"github.com/codenameakshay/dartgo/internal/features"
	. "github.com/codenameakshay/dartgo/internal/model"
)

func init() {
	modelFeatures[Feature_augmentations] = features.FeatureAugmentations
	modelFeatures[Feature_getter_setter_error] = features.FeatureGetter_setter_error
	modelFeatures[Feature_super_parameters] = features.FeatureSuper_parameters
	modelFeatures[Feature_variance] = features.FeatureVariance
}
