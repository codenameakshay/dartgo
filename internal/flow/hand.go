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
