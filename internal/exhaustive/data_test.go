package exhaustive

import "testing"

var idTestFiles = []string{
	"and_pattern", "bool", "bounded_generic_sealed_classes", "cast", "cast2", "cast_nested_sealed", "cast_nullable",
	"class_members", "dynamic_members", "empty", "enum", "enum_members", "extension_members", "extension_type_members",
	"extension_types", "f_bounded", "function_bounded_sealed_classes", "function_type_members", "future_or",
	"future_or_members", "generic_class", "generic_enum", "generic_extension_members", "generic_nested_sealed_classes",
	"generic_sealed_class", "intersect", "issue2878_example0", "issue2878_example1", "issue2878_example2",
	"issue2878_example3", "issue2878_example4", "issue51854", "issue51873", "issue51878", "issue51897", "issue51973",
	"issue51986", "issue52041", "issue52212", "issue52800", "issue52908", "issue54125", "issue56998", "issue59927",
	"issue60264", "list", "map", "multiple", "nested_sealed_classes", "never_members", "not_null", "null_assert",
	"null_check", "null_members", "nullable_members", "num", "object_members", "object_pattern", "or_pattern",
	"private/*", "record", "record_literal", "record_literal_named", "record_members", "record_sealed", "relational",
	"restrictive_cast", "sealed_cast", "sealed_class", "type_variable", "type_variable_members", "unknown",
	"unsound_cast", "variable_pattern", "void_members", "when",
}

func TestDataIDTests(t *testing.T) {
	for _, name := range idTestFiles {
		t.Run(name, func(t *testing.T) {
			t.Skip("id-testing harness (pkg/_fe_analyzer_shared/test/exhaustiveness/data/" + name + ".dart) needs the real front end to resolve and annotate the Dart program")
		})
	}
}
