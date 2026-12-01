package typeinfer

import (
	. "github.com/codenameakshay/dartgo/internal/flow"
	"testing"
)

// Ported from 3.14 flow_analysis_test.dart, commit 623d6a133c7.
func TestFlow314FinalVariables(t *testing.T) {
	runDartMain(t, func() any {
		var h FlowAnalysisTestHarness
		SetUp(func() any { TypeRegistry_init(); h = NewFlowAnalysisTestHarness(); return nil })
		TearDown(func() any { TypeRegistry_uninit(); return nil })
		DartTest("list subpattern must not promote this to element type", func() any {
			h.SetThisType("Object?")
			h.Run([]ProtoStatement{IfCase_(This_(), ListPattern_([]ListPatternElement{Wildcard(nil, rtPtr("int"))}, rtPtr("Object?")), []ProtoStatement{CheckPromoted_(This_(), rtPtr("List<Object?>"))}, nil)}, nil, false, map[string]struct{}{})
			return nil
		})
		for _, assert := range []bool{false, true} {
			name := "null check"
			if assert {
				name = "null assert"
			}
			DartTest(name+" promotes this", func() any {
				h.SetThisType("Object?")
				pattern := Wildcard(nil, nil).NullCheck()
				if assert {
					pattern = Wildcard(nil, nil).NullAssert()
				}
				h.Run([]ProtoStatement{IfCase_(This_(), pattern, []ProtoStatement{CheckPromoted_(This_(), rtPtr("Object"))}, nil)}, nil, false, map[string]struct{}{})
				return nil
			})
		}

		for _, disabled := range []bool{false, true} {
			name := "enabled"
			if disabled {
				name = "disabled"
			}
			DartTest("closure definite unassignment/"+name, func() any {
				if disabled {
					h.DisableInferenceUpdate4()
				}
				x := NewVar("x", nil, true, nil)
				h.Run([]ProtoStatement{Declare(x, nil, nil, false, false, rtPtr("int?")), CheckUnassigned_(x, true), LocalFunction_([]ProtoStatement{CheckUnassigned_(x, false)}), CheckUnassigned_(x, true), x.Write(Expr("int"))}, nil, false, map[string]struct{}{})
				return nil
			})
			DartTest("while definite unassignment/"+name, func() any {
				if disabled {
					h.DisableInferenceUpdate4()
				}
				x := NewVar("x", nil, true, nil)
				h.Run([]ProtoStatement{Declare(x, nil, nil, false, true, rtPtr("int?")), CheckUnassigned_(x, true), While_(Expr("bool"), []ProtoStatement{CheckUnassigned_(x, false), x.Write(Expr("int"))}), CheckUnassigned_(x, false)}, nil, false, map[string]struct{}{})
				return nil
			})
			DartTest("catch definite unassignment/"+name, func() any {
				if disabled {
					h.DisableInferenceUpdate4()
				}
				x := NewVar("x", nil, true, nil)
				h.Run([]ProtoStatement{Declare(x, nil, nil, false, true, rtPtr("int?")), CheckUnassigned_(x, true), Try_([]ProtoStatement{x.Write(Expr("int"))}).Catch_([]ProtoStatement{CheckUnassigned_(x, false)}, nil, nil, rtPtr("Object"))}, nil, false, map[string]struct{}{})
				return nil
			})
			DartTest("closure preserves late final promotion/"+name, func() any {
				if disabled {
					h.DisableInferenceUpdate4()
				}
				x := NewVar("x", nil, true, nil)
				var check ProtoStatement = CheckPromoted_(x, rtPtr("int"))
				if disabled {
					check = CheckNotPromoted(x)
				}
				h.Run([]ProtoStatement{Declare(x, nil, nil, false, true, rtPtr("int?")), If_(Expr("bool"), []ProtoStatement{x.Write(Expr("int"))}, nil), CheckAssigned_(x, false), CheckUnassigned_(x, false), If_(x.NotEq(NullLiteral_()), []ProtoStatement{LocalFunction_([]ProtoStatement{check})}, nil)}, nil, false, map[string]struct{}{})
				return nil
			})
		}
		return nil
	})
}

// 3.14 shared_type.dart makes receiver-inference structural contexts unknown
// types, so they match without consulting nominal subtype operations.
type lookupContext314 struct {
	SharedLookupStructuralContextType
}

func TestReceiverStructuralContextIsUnknown314(t *testing.T) {
	var unknown SharedUnknownType = &lookupContext314{}
	generator := &TypeConstraintGeneratorObj[string, string, string, string]{}
	if !generator.PerformSubtypeConstraintGenerationInternal(nil, unknown, "", false) {
		t.Fatal("a structural receiver context should match as an unknown type")
	}
}
