package flow

import "reflect"

func isAbsentArgument(value any) bool {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Pointer, reflect.Chan, reflect.UnsafePointer:
		return v.IsZero()
	default:
		return false
	}
}

func addNonPromotionReason(reasons map[SharedTypeView]NonPromotionReason, typ SharedTypeView, reason NonPromotionReason, replace bool) {
	for key := range reasons {
		if key.Equal(typ) {
			if replace {
				reasons[key] = reason
			}
			return
		}
	}
	reasons[typ] = reason
}

type TypeAnalyzerOptions struct {
	PromotionChainIntersectionJoinEnabled bool
	ReceiverTypeInferenceEnabled          bool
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

// promotionModelIntersectionJoin mirrors the 3.14 intersection-join experiment.
func promotionModelIntersectionJoin(chain1, chain2 []SharedTypeView, ops FlowAnalysisTypeOperations) []SharedTypeView {
	if len(chain1) == 0 {
		return chain1
	}
	if len(chain2) == 0 {
		return chain2
	}
	if len(chain1) > len(chain2) {
		chain1, chain2 = chain2, chain1
	}
	i1, i2 := 0, 0
	var result []SharedTypeView
	for {
		t1, t2 := chain1[i1], chain2[i2]
		advance1, advance2 := false, false
		if t1.Equal(t2) {
			if result != nil {
				result = append(result, t1)
			}
			advance1, advance2 = true, true
		} else if ops.IsSubtypeOf(t1, t2) {
			advance2 = true
		} else {
			if result == nil {
				result = append(make([]SharedTypeView, 0, len(chain1)), chain1[:i1]...)
			}
			advance1 = true
		}
		if advance1 {
			i1++
			if i1 == len(chain1) {
				if result != nil {
					return result
				}
				return chain1
			}
		}
		if advance2 {
			i2++
			if i2 == len(chain2) {
				if result != nil {
					return result
				}
				return chain1[:i1]
			}
		}
	}
}

// A general subpattern matches a derived value, not the enclosing scrutinee.
type _subpatternContextObj struct {
	_patternContextObj
	previousScrutinee _Reference
}

func new_SubpatternContext(matchedValueInfo _Reference, previousScrutinee _Reference) *_subpatternContextObj {
	context := &_subpatternContextObj{previousScrutinee: previousScrutinee}
	init__PatternContext(&context._patternContextObj, context, matchedValueInfo)
	return context
}

func (this *_subpatternContextObj) _debugType() string { return "_SubpatternContext" }
