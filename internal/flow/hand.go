package flow

type TypeAnalyzerOptions struct {
	PatternsEnabled                       bool
	InferenceUpdate3Enabled               bool
	RespectImplicitlyTypedVarInitializers bool
	FieldPromotionEnabled                 bool
	InferenceUpdate4Enabled               bool
	ThisPromotionEnabled                  bool
	SoundFlowAnalysisEnabled              bool
}

type PromotionKeyStoreBase interface {
	MakeTemporaryKey() int
	ThisPromotionKey() int
}

func asNode[N comparable, S comparable](s S) N { return any(s).(N) }

func NewTypeAnalyzerOptions(fieldPromotionEnabled, inferenceUpdate3Enabled, inferenceUpdate4Enabled, patternsEnabled, respectImplicitlyTypedVarInitializers, soundFlowAnalysisEnabled, thisPromotionEnabled bool) TypeAnalyzerOptions {
	return TypeAnalyzerOptions{
		PatternsEnabled:                       patternsEnabled,
		InferenceUpdate3Enabled:               inferenceUpdate3Enabled,
		RespectImplicitlyTypedVarInitializers: respectImplicitlyTypedVarInitializers,
		FieldPromotionEnabled:                 fieldPromotionEnabled,
		InferenceUpdate4Enabled:               inferenceUpdate4Enabled,
		ThisPromotionEnabled:                  thisPromotionEnabled,
		SoundFlowAnalysisEnabled:              soundFlowAnalysisEnabled,
	}
}
