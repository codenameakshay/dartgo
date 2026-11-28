package typeinfer

import . "github.com/codenameakshay/dartgo/internal/flow"

type Rec_F0_TypeDeclarationMatchResult_TypeDe_ef4dcc4f[T0 comparable, T1 comparable] struct {
	F0 TypeDeclarationMatchResult[T0, T1]
	F1 TypeDeclarationMatchResult[T0, T1]
}

func asNode[N comparable, S comparable](s S) N { return any(s).(N) }

type namedView interface{ Unwrap() SharedType }

func unwrapNamedView(named []Rec_F0_string_F1_SharedTypeView) []Rec_F0_string_F1_SharedType {
	out := make([]Rec_F0_string_F1_SharedType, len(named))
	for i, n := range named {
		out[i] = Rec_F0_string_F1_SharedType{F0: n.F0, F1: n.F1.Unwrap()}
	}
	return out
}

func unwrapNamedSchema(named []Rec_F0_string_F1_SharedTypeSchemaView) []Rec_F0_string_F1_SharedType {
	out := make([]Rec_F0_string_F1_SharedType, len(named))
	for i, n := range named {
		out[i] = Rec_F0_string_F1_SharedType{F0: n.F0, F1: n.F1.Unwrap()}
	}
	return out
}

func unwrapPositional[V namedView](positional []V) []SharedType {
	out := make([]SharedType, len(positional))
	for i, p := range positional {
		out[i] = p.Unwrap()
	}
	return out
}

func wrapTypeParameterViews(ps []SharedTypeParameter) []SharedTypeParameterView {
	out := make([]SharedTypeParameterView, len(ps))
	for i, p := range ps {
		out[i] = NewSharedTypeParameterView(p)
	}
	return out
}
