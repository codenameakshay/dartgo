package resolve_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFinal314RecoveryOracle(t *testing.T) {
	if os.Getenv("DARTGO_SDK") == "" {
		t.Skip("set DARTGO_SDK for SDK-backed recovery regressions")
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	binary := os.Getenv("DARTGO_TEST_BINARY")
	if binary == "" {
		binary = filepath.Join(t.TempDir(), "dartgo")
		cmd := exec.Command("go", "build", "-o", binary, "./cmd/dartgo")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build: %v\n%s", err, out)
		}
	}
	for _, tc := range []struct{ mode, suite, name string }{
		{"diags", "diagnostics", "use_of_nullable_value__test_assignment_plusEq_propertyAccess3"},
		{"diags", "diagnostics", "use_of_nullable_value__test_assignment_plusEq_simpleIdentifier"},
		{"diags", "diagnostics", "use_of_nullable_value__test_cascade_nullable_indexed_assignment"},
		{"diags", "diagnostics", "use_of_nullable_value__test_indexExpression_nullable"},
		{"diags", "diagnostics", "use_of_nullable_value__test_minusEq_nullable"},
		{"diags", "diagnostics", "use_of_nullable_value__test_plusEq_nullable"},

		{"diags", "diagnostics", "null_safety_read_write__test_lateFinalNullable_definitelyUnassigned_readWrite_compoundAssignment"},
		{"diags", "diagnostics", "null_safety_read_write__test_lateFinalNullable_neither_readWrite_compoundAssignment"},
		{"diags", "diagnostics", "receiver_of_type_never__test_indexExpression_neverQ_readWrite"},
		{"diags", "diagnostics", "receiver_of_type_never__test_indexExpression_neverQ_write"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_never_read"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_never_readWrite"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_never_read_hashCode"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_never_read_hashCode_typeAlias"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_never_read_unknown_typeAlias"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_never_tearOff_toString"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_never_write"},
		{"diags", "diagnostics", "undefined_identifier__test_inheritedGetter_shadowedBy_topLevelSetter"},
		{"diags", "diagnostics", "undefined_setter__test_functionAlias_typeInstantiated"},

		{"resolved", "resolution", "assignment__test_propertyAccess_parenthesized_functionCall_ifNull"},
		{"resolved", "resolution", "cascade_expression_resolution__test_nullAware_nullTarget_method"},
		{"resolved", "resolution", "extension_method__test_static_getter_failure_onDynamic"},
		{"resolved", "resolution", "extension_method__test_static_getter_failure_onNever"},
		{"resolved", "resolution", "function_reference__test_instanceMethod_explicitReceiver_typeParameter"},
		{"resolved", "resolution", "function_reference__test_instanceMethod_nullAware_targetOfCall"},
		{"resolved", "resolution", "function_reference__test_superExpression"},
		{"resolved", "resolution", "method_invocation__test_error_ambiguousImport_topFunction_generic"},
		{"resolved", "resolution", "non_nullable__test_member_potentiallyNullable_called"},
		{"resolved", "resolution", "unqualified_name_assignment_target__test_compound_topLevelSetter_ambiguous_missingGetter"},
		{"resolved", "resolution", "unqualified_name_assignment_target__test_ifNull_topLevelSetter_missingGetter"},
		{"resolved", "resolution", "assignment__test_functionTypeAlias_instantiated_compound"},
		{"resolved", "resolution", "assignment__test_functionTypeAlias_instantiated_setter"},
		{"resolved", "resolution", "assignment__test_functionTypeAlias_instantiated_setter_prefixed"},
		{"resolved", "resolution", "constructor_tear_off__test_functionTypeAlias_instantiated_getter"},
		{"resolved", "resolution", "prefix_expression__test_functionTypeAlias_instantiated_property_increment"},
		{"resolved", "resolution", "function_reference__test_typeAlias_function_unknownProperty"},
		{"resolved", "resolution", "function_reference__test_typeAlias_typeVariable_unknownProperty"},
		{"diags", "diagnostics", "assignment_to_method__test_instance_extendedHasMethod_extensionHasSetter"},
		{"diags", "diagnostics", "assignment_to_method__test_prefixedIdentifier_instanceMethod"},
		{"diags", "diagnostics", "mixin_subtype_of_base_is_not_base__test_mixin_implements_hasAugmentation_withImplementsClause"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyAccess_toString"},
		{"diags", "diagnostics", "receiver_of_type_never__test_propertyExtraction_never_alias"},
		{"diags", "diagnostics", "receiver_of_type_never__test_throw_getter_hashCode"},
		{"diags", "diagnostics", "subtype_of_base_is_not_base_final_or_sealed__test_class_implements_hasAugmentation_withImplementsClause"},
		{"diags", "diagnostics", "subtype_of_base_is_not_base_final_or_sealed__test_mixinClass_with_hasAugmentation_withWithClause"},
		{"diags", "diagnostics", "subtype_of_final_is_not_base_final_or_sealed__test_class_extends_inAugmentation"},
		{"diags", "diagnostics", "super_in_extension_type__test_call"},
		{"diags", "diagnostics", "super_in_extension_type__test_index"},
		{"diags", "diagnostics", "super_in_extension_type__test_prefixOperator"},
		{"diags", "diagnostics", "undefined_identifier__test_annotation_importPrefix"},
		{"diags", "diagnostics", "use_of_nullable_value__test_propertyAccess_setter_nullable"},
		{"diags", "diagnostics", "assignment_to_method__test_propertyAccess_instanceMethod"},
		{"diags", "diagnostics", "dead_code__test_cascaded_deadCode"},
		{"diags", "diagnostics", "dead_code__test_nullawareCascaded_deadCode"},
		{"diags", "diagnostics", "dead_code__test_parameterized_cascaded_deadCode"},
		{"diags", "diagnostics", "dead_code__test_parameterized_nullawareCascaded_deadCode"},
		{"diags", "diagnostics", "new_with_undefined_constructor__test_unnamedViaNew"},
		{"resolved", "resolution", "metadata__test_value_invalid_class_staticMethod_typeArguments"},
		{"resolved", "resolution", "yield_statement__test_downInference_function_syncStar"},
		{"resolved", "resolution", "yield_statement__test_downInference_method_syncStar"},
		{"resolved", "resolution", "yield_statement__test_downInference_functionExpression_syncStar"},
		{"resolved", "resolution", "function_expression__test_contextFunctionType_returnType_async_expressionBody3"},
		{"resolved", "resolution", "method_invocation__test_receiverMethod_parenthesizedExpression_neverAlias"},
		{"resolved", "resolution", "index_expression__test_write_never_alias"},
		{"resolved", "resolution", "dot_shorthand_property_access__test_postfixDecrement_indexExpression"},
		{"resolved", "resolution", "dot_shorthand_property_access__test_prefixDecrement_indexExpression"},
		{"resolved", "resolution", "extension_method__test_static_setter_failure_onDynamic"},
		{"resolved", "resolution", "extension_method__test_static_setter_failure_onNever"},
		{"resolved", "resolution", "extension_method__test_instance_setter_asGetter"},
		{"resolved", "resolution", "prefix_expression__test_plusPlus_notLValue_extensionOverride"},
		{"resolved", "resolution", "extension_override__test_indexExpression_write_nullAware"},
		{"resolved", "resolution", "index_expression__test_receiverIndexAssignmentTarget_extensionOverride"},
		{"resolved", "resolution", "function_expression_invocation__test_neverQ"},
		{"diags", "diagnostics", "const_with_non_constant_argument__test_classShadowedBySetter"},
		{"diags", "diagnostics", "dead_code__test_plain_deadCode"},
		{"resolved", "resolution", "extension_override__test_invalidTarget_ifNull"},
		{"resolved", "resolution", "extension_override__test_operator_onTearOff"},
		{"resolved", "resolution", "local_function__test_recursiveReference_ifStatement_nonBlock"},
		{"resolved", "resolution", "function_reference__test_staticMethod_explicitReceiver_prefix_typeAlias"},
		{"resolved", "resolution", "comment__test_extension_invalid_extendedFunctionType_instanceMethod_unqualified"},
		{"resolved", "resolution", "property_access__test_invalidSelector_this"},
		{"resolved", "resolution", "function_reference__test_extensionMethod_extensionOverride_cascade"},
		{"diags", "diagnostics", "receiver_of_type_never__test_indexExpression_never_read_nullAware"},
	} {
		t.Run(tc.mode+"/"+tc.name, func(t *testing.T) {
			cache := "diags-oracle"
			if tc.mode == "resolved" {
				cache = "resolved-oracle"
			}
			want, err := os.ReadFile(filepath.Join(root, "out", cache, tc.name+".txt"))
			if os.IsNotExist(err) {
				t.Skip("populate the oracle cache with the full gates first")
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := exec.Command(binary, tc.mode, "dump", filepath.Join(root, "testdata/fixtures", tc.suite, tc.name)).CombinedOutput()
			if err != nil {
				t.Fatalf("dartgo: %v\n%s", err, got)
			}
			if !bytes.Equal(want, got) {
				t.Errorf("oracle:\n%sdartgo:\n%s", want, got)
			}
		})
	}
}
