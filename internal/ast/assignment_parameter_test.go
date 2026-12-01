package ast

import (
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"testing"
)

func TestAssignmentCorrespondingParameter(t *testing.T) {
	for _, indexed := range []bool{false, true} {
		for _, op := range []*scanner.TokenType{scanner.TokenTypeEq, scanner.TokenTypeQuestionQuestionEq, scanner.TokenTypePlusEq} {
			rhs := dummySimpleIdentifier(false)
			var lhs Expression = dummySimpleIdentifier(false)
			if indexed {
				lhs = dummyIndexExpression(false)
			}
			assignment := NewAssignmentExpression(lhs, scanner.NewToken(op, 0, nil), rhs)
			value := model.NewFormalParameterElementImpl_synthetic(nil, model.DynamicTypeImpl_instance, model.ParameterKind_REQUIRED, nil)
			index := model.NewFormalParameterElementImpl_synthetic(nil, model.DynamicTypeImpl_instance, model.ParameterKind_REQUIRED, nil)
			operatorArg := model.NewFormalParameterElementImpl_synthetic(nil, model.DynamicTypeImpl_instance, model.ParameterKind_REQUIRED, nil)
			setter := assignmentTestMethod()
			params := []model.FormalParameterElementImpl{value}
			if indexed {
				params = append([]model.FormalParameterElementImpl{index}, params...)
			}
			assignmentTestParameters(setter, params)
			operator := assignmentTestMethod()
			assignmentTestParameters(operator, []model.FormalParameterElementImpl{operatorArg})
			assignment.SetWriteElement(setter)
			assignment.SetElement(operator)
			want := value
			if !indexed {
				want = nil
			}
			if op == scanner.TokenTypePlusEq {
				want = operatorArg
			}
			if got := CorrespondingParameter(rhs); got != want {
				t.Errorf("indexed=%v op=%s: got %v, want %v", indexed, op.Lexeme, got, want)
			}
			if got := CorrespondingParameter(lhs); got != nil {
				t.Error("left side has corresponding parameter")
			}
		}
	}
}

func assignmentTestMethod() model.MethodElementImpl {
	ref := model.NewRootReference().GetOrCreateLibrary("package:test/test.dart").DeclareClass("C").DeclareMethod("m")
	return model.NewMethodElementImpl(model.NewMethodFragmentImpl(nil), nil, ref)
}
func assignmentTestParameters(method model.MethodElementImpl, params []model.FormalParameterElementImpl) {
	fragments := make([]model.FormalParameterFragmentImpl, len(params))
	for i, p := range params {
		fragments[i] = p.FirstFragment().(model.FormalParameterFragmentImpl)
	}
	method.FirstFragment().(model.MethodFragmentImpl).SetFormalParameters(fragments)
}

func TestSetterAssignmentCorrespondingParameter(t *testing.T) {
	for _, op := range []*scanner.TokenType{scanner.TokenTypeEq, scanner.TokenTypeQuestionQuestionEq} {
		rhs := dummySimpleIdentifier(false)
		a := NewAssignmentExpression(dummySimpleIdentifier(false), scanner.NewToken(op, 0, nil), rhs)
		value := model.NewFormalParameterElementImpl_synthetic(nil, model.DynamicTypeImpl_instance, model.ParameterKind_REQUIRED, nil)
		ref := model.NewRootReference().GetOrCreateLibrary("package:test/test.dart").DeclareSetter("s")
		fragment := model.NewSetterFragmentImpl(nil)
		fragment.SetFormalParameters([]model.FormalParameterFragmentImpl{value.FirstFragment().(model.FormalParameterFragmentImpl)})
		a.SetWriteElement(model.NewSetterElementImpl(ref, fragment))
		if CorrespondingParameter(rhs) != value {
			t.Fatal("valid setter assignment lost its value parameter")
		}
	}
}
