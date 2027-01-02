// Port of the parts of experiments/flags.dart and parser/experimental_features.dart
// the parser reads.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

type Version struct{ Major, Minor int }

func (v Version) ToText() string { return itoa(v.Major) + "." + itoa(v.Minor) }

func itoa(n int) string { return dartStr(n) }

type ExperimentalFlag int

const (
	ExperimentalFlagAnonymousMethods ExperimentalFlag = iota
	ExperimentalFlagAugmentations
	ExperimentalFlagClassModifiers
	ExperimentalFlagConstFunctions
	ExperimentalFlagConstantUpdate2018
	ExperimentalFlagConstructorTearoffs
	ExperimentalFlagControlFlowCollections
	ExperimentalFlagDataAssets
	ExperimentalFlagDigitSeparators
	ExperimentalFlagDotShorthands
	ExperimentalFlagEnhancedEnums
	ExperimentalFlagEnhancedParts
	ExperimentalFlagExtensionMethods
	ExperimentalFlagGenericMetadata
	ExperimentalFlagGetterSetterError
	ExperimentalFlagInferenceUpdate1
	ExperimentalFlagInferenceUpdate2
	ExperimentalFlagInferenceUpdate3
	ExperimentalFlagInferenceUpdate4
	ExperimentalFlagInferenceUsingBounds
	ExperimentalFlagInlineClass
	ExperimentalFlagMacros
	ExperimentalFlagNamedArgumentsAnywhere
	ExperimentalFlagNativeAssets
	ExperimentalFlagNonNullable
	ExperimentalFlagNonfunctionTypeAliases
	ExperimentalFlagNullAwareElements
	ExperimentalFlagPatterns
	ExperimentalFlagPrimaryConstructors
	ExperimentalFlagPrivateNamedParameters
	ExperimentalFlagPromotionChainIntersectionJoin
	ExperimentalFlagReceiverTypeInference
	ExperimentalFlagRecordUse
	ExperimentalFlagRecords
	ExperimentalFlagSealedClass
	ExperimentalFlagSetLiterals
	ExperimentalFlagSingleCombinators
	ExperimentalFlagSoundFlowAnalysis
	ExperimentalFlagSpreadCollections
	ExperimentalFlagStaticExtensions
	ExperimentalFlagSuperParameters
	ExperimentalFlagTestExperiment
	ExperimentalFlagThisPromotion
	ExperimentalFlagTripleShift
	ExperimentalFlagUnnamedLibraries
	ExperimentalFlagUnquotedImports
	ExperimentalFlagVariance
)

var experimentalFlagIdents = [...]string{"anonymousMethods", "augmentations", "classModifiers", "constFunctions", "constantUpdate2018", "constructorTearoffs", "controlFlowCollections", "dataAssets", "digitSeparators", "dotShorthands", "enhancedEnums", "enhancedParts", "extensionMethods", "genericMetadata", "getterSetterError", "inferenceUpdate1", "inferenceUpdate2", "inferenceUpdate3", "inferenceUpdate4", "inferenceUsingBounds", "inlineClass", "macros", "namedArgumentsAnywhere", "nativeAssets", "nonNullable", "nonfunctionTypeAliases", "nullAwareElements", "patterns", "primaryConstructors", "privateNamedParameters", "promotionChainIntersectionJoin", "receiverTypeInference", "recordUse", "records", "sealedClass", "setLiterals", "singleCombinators", "soundFlowAnalysis", "spreadCollections", "staticExtensions", "superParameters", "testExperiment", "thisPromotion", "tripleShift", "unnamedLibraries", "unquotedImports", "variance"}

var experimentalFlagNames = [...]string{"anonymous-methods", "augmentations", "class-modifiers", "const-functions", "constant-update-2018", "constructor-tearoffs", "control-flow-collections", "data-assets", "digit-separators", "dot-shorthands", "enhanced-enums", "enhanced-parts", "extension-methods", "generic-metadata", "getter-setter-error", "inference-update-1", "inference-update-2", "inference-update-3", "inference-update-4", "inference-using-bounds", "inline-class", "macros", "named-arguments-anywhere", "native-assets", "non-nullable", "nonfunction-type-aliases", "null-aware-elements", "patterns", "primary-constructors", "private-named-parameters", "promotion-chain-intersection-join", "receiver-type-inference", "record-use", "records", "sealed-class", "set-literals", "single-combinators", "sound-flow-analysis", "spread-collections", "static-extensions", "super-parameters", "test-experiment", "this-promotion", "triple-shift", "unnamed-libraries", "unquoted-imports", "variance"}

func (f ExperimentalFlag) Name() string { return experimentalFlagNames[f] }

func (f ExperimentalFlag) String() string { return "ExperimentalFlag." + experimentalFlagIdents[f] }

var experimentalFlagDefaults = [...]bool{false, false, true, false, true, true, true, false, true, true, true, false, true, true, true, true, true, true, false, true, true, false, true, true, true, true, true, true, true, true, false, false, true, true, true, true, false, true, true, false, true, false, false, true, true, false, false}

var experimentalFlagVersions = [...]Version{{3, 14}, {3, 14}, {3, 0}, {3, 14}, {2, 0}, {2, 15}, {2, 0}, {3, 14}, {3, 6}, {3, 10}, {2, 17}, {3, 14}, {2, 6}, {2, 14}, {3, 9}, {2, 18}, {3, 2}, {3, 4}, {3, 14}, {3, 7}, {3, 3}, {3, 14}, {2, 17}, {3, 10}, {2, 12}, {2, 13}, {3, 8}, {3, 0}, {3, 13}, {3, 12}, {3, 14}, {3, 14}, {3, 13}, {3, 0}, {3, 0}, {2, 0}, {3, 14}, {3, 9}, {2, 0}, {3, 14}, {2, 17}, {3, 14}, {3, 14}, {2, 14}, {2, 19}, {3, 14}, {3, 14}}

func (f ExperimentalFlag) IsEnabledByDefault() bool {
	return experimentalFlagDefaults[f] && !sdkver.Before(experimentalFlagVersions[f].Major, experimentalFlagVersions[f].Minor, 0)
}

func (f ExperimentalFlag) ExperimentEnabledVersion() Version { return experimentalFlagVersions[f] }

// ExperimentalFeatures says which experiments are on while parsing.
type ExperimentalFeatures interface {
	IsExperimentEnabled(flag ExperimentalFlag) bool
}

// BuildScannerConfiguration is the ExperimentalFeaturesExtension of the same name.
func BuildScannerConfiguration(f ExperimentalFeatures) *scanner.ScannerConfiguration {
	return &scanner.ScannerConfiguration{
		EnableTripleShift:   f.IsExperimentEnabled(ExperimentalFlagTripleShift),
		EnableAugmentations: f.IsExperimentEnabled(ExperimentalFlagAugmentations),
	}
}

// GetExperimentNotEnabledMessage is getExperimentNotEnabledMessage of experiments/errors.dart.
func getExperimentNotEnabledMessage(flag ExperimentalFlag) *diag.Message {
	if flag.IsEnabledByDefault() {
		return diag.ExperimentNotEnabled.WithArguments(flag.ExperimentEnabledVersion().ToText(), flag.Name())
	}
	return diag.ExperimentNotEnabledOffByDefault.WithArguments(flag.Name())
}
