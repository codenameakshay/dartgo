package diagnostic

import (
	"strings"
	"sync"

	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// olderText is the text a code had before Dart 3.minor, with the placeholders numbered for
// the arguments dartgo passes.
type olderText struct {
	minor               int
	problem, correction string
}

// olderTexts has the codes whose text changed since the oldest supported SDK, oldest text
// first.
var olderTexts = sync.OnceValue(func() map[string][]olderText {
	return map[string][]olderText{
		"always_specify_types_split_to_types": {
			{14, "Missing type annotation.", "Try splitting the declaration and specify the different type annotations."},
		},
		"ambiguous_import": {
			{14, "The name '{1}' is defined in the libraries {2}.", "Try using 'as prefix' for one of the import directives, or hiding the name from all but one of the imports."},
		},
		"anonymous_method_wrong_parameter_type": {
			{13, "The receiver type '{0}' must be assignable to the formal parameter type '{1}' of an anonymous method.", "Try removing the parameter type, or make it a supertype of the receiver type."},
		},
		"avoid_field_initializers_in_const_classes": {
			{14, "Fields in 'const' classes should not have initializers.", "Try converting the field to a getter or initialize the field in the constructors."},
		},
		"deferred_import_of_extension": {
			{13, "Imports of deferred libraries must hide all extensions.", "Try adding either a show combinator listing the names you need to reference or a hide combinator listing all of the extensions."},
		},
		"discarded_futures": {
			{14, "'Future'-returning calls in a non-'async' function.", "Try converting the enclosing function to be 'async' and then 'await' the future, or wrap the expression in 'unawaited'."},
		},
		"invalid_comment_reference": {
			{14, "Comment references should contain a possibly prefixed identifier and can start with 'new', but shouldn't contain anything else.", ""},
		},
		"invalid_export_of_internal_element_indirectly": {
			{12, "The member '{0}' can't be exported as a part of a package's public API, but is indirectly exported as part of the signature of '{1}'.", "Try using a hide clause to hide '{0}'."},
		},
		"invalid_runtime_check_with_js_interop_types_dart_is_js": {
			{12, "Runtime check between '{0}' and '{1}' checks whether a Dart value is a JS interop type, which might not be platform-consistent.", ""},
		},
		"matching_super_parameters": {
			{14, "The super parameter named '{0}'' does not share the same name as the corresponding parameter in the super constructor, '{1}'.", "Try using the name of the corresponding parameter in the super constructor."},
		},
		"missing_dependency": {
			{12, "Missing a dependency on imported package '{0}'.", "Try adding {0}."},
		},
		"no_literal_bool_comparisons": {
			{14, "Unnecessary comparison to a boolean literal.", "Remove the comparison and use the negate `!` operator if necessary."},
		},
		"non_const_call_to_literal_constructor": {
			{14, "This instance creation must be 'const', because the {0} constructor is marked as '@literal'.", "Try adding a 'const' keyword."},
		},
		"non_const_call_to_literal_constructor_using_new": {
			{14, "This instance creation must be 'const', because the {0} constructor is marked as '@literal'.", "Try replacing the 'new' keyword with 'const'."},
		},
		"nullable_type_in_extends_clause": {
			{13, "A class can't extend a nullable type.", "Try removing the question mark."},
		},
		"nullable_type_in_implements_clause": {
			{13, "A class, mixin, or extension type can't implement a nullable type.", "Try removing the question mark."},
		},
		"nullable_type_in_on_clause": {
			{13, "A mixin can't have a nullable type as a superclass constraint.", "Try removing the question mark."},
		},
		"nullable_type_in_with_clause": {
			{13, "A class or mixin can't mix in a nullable type.", "Try removing the question mark."},
		},
		"prefer_initializing_formals": {
			{14, "Use an initializing formal to assign a parameter to a field.", "Try using an initialing formal ('this.{0}') to initialize the field."},
		},
		"replaced_lint_use": {
			{12, "'{0}' was replaced by '{2}' in Dart '{1}'.", "Replace '{0}' with '{1}'."},
		},
		"representation_field_modifier": {
			{12, "Representation fields can't have modifiers.", "Try removing the modifier."},
		},
		"strict_top_level_inference_split_to_types": {
			{14, "Missing type annotation.", "Try splitting the declaration and specify the different type annotations."},
		},
		"throw_in_finally": {
			{14, "Use of '{0}' in 'finally' block.", "Try moving the '{0}' outside the 'finally' block."},
		},
		"unawaited_futures": {
			{14, "Missing an 'await' for the 'Future' computed by this expression.", "Try adding an 'await' or wrapping the expression with 'unawaited'."},
		},
		"use_late_for_private_fields_and_variables": {
			{14, "Use 'late' for private members with a non-nullable type.", "Try making adding the modifier 'late'."},
		},
		"wrong_number_of_type_arguments_dot_shorthand_constructor": {
			{12, "The constructor '{0}.{1}' doesn't have type parameters.", "Try removing the type arguments, or adding a class name, followed by the type arguments, then the constructor name."},
		},
	}
})

// texts is the problem and correction template of c in the target SDK.
func (c *Code) texts() (problem, correction string) {
	if sdkver.Before(3, 14, 0) {
		for _, t := range olderTexts()[c.Unique()] {
			if sdkver.Before(3, t.minor, 0) {
				return t.problem, t.correction
			}
		}
	}
	return c.Problem, c.Correction
}

// ProblemTemplate is the problem message template of c in the target SDK.
func (c *Code) ProblemTemplate() string {
	problem, _ := c.texts()
	return problem
}

// namesChanged lists the code names that Dart 3.minor added and removed.
var namesChanged = []struct {
	minor          int
	added, removed []string
}{
	{14,
		[]string{"ambiguous_comment_reference", "augmentation_variable_different_getter_setter_types", "different_inherited_getter_and_setter_types", "doc_import_in_part_file", "exclude_invalid_glob", "extension_augmentation_without_name", "incompatible_plugin_source", "js_interop_extension_constructor_js_annotation_has_no_effect", "mixin_augmentation_has_on_clause"},
		[]string{"deprecated_new_in_comment_reference", "doc_import_cannot_have_combinators", "doc_import_cannot_have_prefix", "non_constant_annotation_constructor", "plugins_in_inner_options", "undefined_annotation"}},
	{13,
		[]string{"analysis_options_deprecated_plugins", "augmentation_formal_parameter_modifier_extra", "augmentation_formal_parameter_modifier_missing", "augmentation_formal_parameter_type_mismatch", "augmentation_named_formal_parameter_extra", "augmentation_named_formal_parameter_missing", "augmentation_of_mixin_application_class", "augmentation_optional_positional_formal_parameter_count", "augmentation_positional_formal_parameter_name", "augmentation_required_positional_formal_parameter_count", "augmentation_return_type_mismatch", "augments_constant_variable", "constant_variable_augmentation", "declaration_already_complete", "default_value_already_specified_in_augmentation_chain", "extension_primary_constructor", "extension_type_augmentation_specifies_representation_field", "factory_not_complete_after_augmentations", "function_not_complete_after_augmentations", "implements_super_class_constraint", "induced_getter_not_complete_after_augmentations", "induced_getter_without_body", "induced_setter_not_complete_after_augmentations", "induced_setter_without_body", "initializing_declaring_parameter", "invalid_return_type_for_then", "mixin_class_declaration_with_clause", "mixin_modifier_mixin_application_class_with_multiple_mixins", "mixin_primary_constructor", "super_initializing_declaring_parameter", "unawaited_return_in_try_block"},
		[]string{}},
	{12,
		[]string{"anonymous_method_wrong_parameter_list", "anonymous_method_wrong_parameter_type", "assignment_to_primary_constructor_parameter", "class_used_as_mixin_declares_generative_constructor", "const_primary_constructor_with_body", "field_initialized_in_declaration_and_initializer_of_primary_constructor", "field_initialized_in_declaration_and_parameter_of_primary_constructor", "invalid_covariant_modifier_in_primary_constructor", "mixin_application_class_augmentation", "mixin_class_declares_non_trivial_generative_constructor", "multiple_primary_constructor_body_declarations", "new_constructor_dot_name", "primary_constructor_body_with_expression_body", "primary_constructor_body_with_modifier", "primary_constructor_cannot_redirect", "tearoff_with_must_be_const_parameter", "typedef_augmentation", "wrong_number_of_type_arguments_element"},
		[]string{"getter_not_assignable_setter_types", "inconsistent_case_expression_types", "invalid_cast_function", "invalid_cast_function_expr", "invalid_cast_literal", "invalid_cast_literal_list", "invalid_cast_literal_map", "invalid_cast_literal_set", "invalid_cast_method", "invalid_cast_new_expr", "invalid_operator_for_super", "missing_dart_library", "missing_terminator_for_parameter_group", "mixin_class_declares_constructor", "multiple_variables_in_for_each", "non_user_definable_operator", "unable_get_content", "unexpected_terminator_for_parameter_group", "wrong_number_of_type_arguments_method", "wrong_terminator_for_parameter_group"}},
}

// PluginsInInnerOptions is a diagnostic code removed in Dart 3.14.0.
var PluginsInInnerOptions = &Code{
	Name:             "plugins_in_inner_options",
	Problem:          "Plugins can only be specified in the root of a pub workspace or the root of a package that isn't in a workspace.",
	Correction:       "Try specifying plugins in an analysis options file at '{0}'.",
	Type:             TypeStaticWarning,
	NumParameters:    1,
	HasPublishedDocs: true,
}

// Names are the lowercase names of the target SDK's codes.
func Names() map[string]bool {
	names := make(map[string]bool, len(Codes))
	for _, c := range Codes {
		names[strings.ToLower(c.Name)] = true
	}
	for _, change := range namesChanged {
		if !sdkver.Before(3, change.minor, 0) {
			break
		}
		for _, name := range change.added {
			delete(names, name)
		}
		for _, name := range change.removed {
			names[name] = true
		}
	}
	return names
}
