package diagnostic

// Data-driven fix (fix_data.yaml) diagnostic codes from
// pkg/analysis_server/lib/src/diagnostic.g.dart (Dart SDK 3.14.0).
// Kept separate from Codes in diagnostic_g.go, which mirrors the analyzer's
// diagnosticCodeValues table.

var ConflictingKey = &CodeWithArguments[func(key, conflictingKey string) LocatableDiagnostic]{
	Code: Code{
		Name:          "conflicting_key",
		Problem:       "The key '{0}' can't be used when '{1}' is also used.",
		Type:          TypeCompileTimeError,
		NumParameters: 2,
	},
}

var ExpectedPrimary = &Code{
	Name:    "expected_primary",
	Problem: "Expected either an identifier or a string literal.",
	Type:    TypeCompileTimeError,
}

var IncompatibleElementKind = &CodeWithArguments[func(oldKind, newKind string) LocatableDiagnostic]{
	Code: Code{
		Name:          "incompatible_element_kind",
		Problem:       "An element of kind '{0}' can't be replaced by an element of kind '{1}'.",
		Type:          TypeCompileTimeError,
		NumParameters: 2,
	},
}

var InvalidChangeForKind = &CodeWithArguments[func(changeKind, elementKind string) LocatableDiagnostic]{
	Code: Code{
		Name:          "invalid_change_for_kind",
		Problem:       "A change of type '{0}' can't be used for an element of kind '{1}'.",
		Type:          TypeCompileTimeError,
		NumParameters: 2,
	},
}

var InvalidCharacter = &CodeWithArguments[func(text string) LocatableDiagnostic]{
	Code: Code{
		Name:          "invalid_character",
		Problem:       "Invalid character '{0}'.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var InvalidKey = &CodeWithArguments[func(keyType string) LocatableDiagnostic]{
	Code: Code{
		Name:          "invalid_key",
		Problem:       "Keys must be of type 'String' but found the type '{0}'.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var InvalidParameterStyle = &CodeWithArguments[func(validStyles string) LocatableDiagnostic]{
	Code: Code{
		Name:          "invalid_parameter_style",
		Problem:       "The parameter style must be one of the following: {0}.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var InvalidRequiredIf = &Code{
	Name:    "invalid_required_if",
	Problem: "The key 'requiredIf' can only be used with optional named parameters.",
	Type:    TypeCompileTimeError,
}

var InvalidValue = &CodeWithArguments[func(key, expectedType, actualType string) LocatableDiagnostic]{
	Code: Code{
		Name:          "invalid_value",
		Problem:       "The value of '{0}' should be of type '{1}' but is of type '{2}'.",
		Type:          TypeCompileTimeError,
		NumParameters: 3,
	},
}

var InvalidValueOneOf = &CodeWithArguments[func(key, allowedValues string) LocatableDiagnostic]{
	Code: Code{
		Name:          "invalid_value_one_of",
		Problem:       "The value of '{0}' must be one of the following: '{1}'.",
		Type:          TypeCompileTimeError,
		NumParameters: 2,
	},
}

var MissingKey = &CodeWithArguments[func(key string) LocatableDiagnostic]{
	Code: Code{
		Name:          "missing_key",
		Problem:       "Missing the required key '{0}'.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var MissingOneOfMultipleKeys = &CodeWithArguments[func(validKeys string) LocatableDiagnostic]{
	Code: Code{
		Name:          "missing_one_of_multiple_keys",
		Problem:       "Exactly one of the following keys must be provided: {0}.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var MissingTemplateEnd = &Code{
	Name:    "missing_template_end",
	Problem: "Missing the end brace for the template.",
	Type:    TypeCompileTimeError,
}

var MissingToken = &CodeWithArguments[func(validKinds string) LocatableDiagnostic]{
	Code: Code{
		Name:          "missing_token",
		Problem:       "Expected to find {0}.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var MissingUri = &Code{
	Name:    "missing_uri",
	Problem: "At least one URI must be provided.",
	Type:    TypeCompileTimeError,
}

var UndefinedVariable = &CodeWithArguments[func(key string) LocatableDiagnostic]{
	Code: Code{
		Name:          "undefined_variable",
		Problem:       "The variable '{0}' isn't defined.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var UnexpectedTransformSetToken = &CodeWithArguments[func(tokenKind string) LocatableDiagnostic]{
	Code: Code{
		Name:          "unexpected_transform_set_token",
		Problem:       "Didn't expect to find {0}.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var UnknownAccessor = &CodeWithArguments[func(accessor string) LocatableDiagnostic]{
	Code: Code{
		Name:          "unknown_accessor",
		Problem:       "The accessor '{0}' is invalid.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var UnsupportedKey = &CodeWithArguments[func(key string) LocatableDiagnostic]{
	Code: Code{
		Name:          "unsupported_key",
		Problem:       "The key '{0}' isn't supported.",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

var UnsupportedStatic = &Code{
	Name:    "unsupported_static",
	Problem: "The key 'static' is only supported for elements in a class, enum, extension, or mixin.",
	Type:    TypeCompileTimeError,
}

var UnsupportedVersion = &Code{
	Name:    "unsupported_version",
	Problem: "Only version '1' is supported at this time.",
	Type:    TypeCompileTimeError,
}

var WrongToken = &CodeWithArguments[func(validKinds, actualKind string) LocatableDiagnostic]{
	Code: Code{
		Name:          "wrong_token",
		Problem:       "Expected to find {0}, but found {1}.",
		Type:          TypeCompileTimeError,
		NumParameters: 2,
	},
}

var YamlSyntaxError = &CodeWithArguments[func(message string) LocatableDiagnostic]{
	Code: Code{
		Name:          "yaml_syntax_error",
		Problem:       "Parse error: {0}",
		Type:          TypeCompileTimeError,
		NumParameters: 1,
	},
}

func init() {
	ConflictingKey.withArguments = func(key, conflictingKey string) LocatableDiagnostic {
		return newLocatable(&ConflictingKey.Code, []any{key, conflictingKey})
	}
	IncompatibleElementKind.withArguments = func(oldKind, newKind string) LocatableDiagnostic {
		return newLocatable(&IncompatibleElementKind.Code, []any{oldKind, newKind})
	}
	InvalidChangeForKind.withArguments = func(changeKind, elementKind string) LocatableDiagnostic {
		return newLocatable(&InvalidChangeForKind.Code, []any{changeKind, elementKind})
	}
	InvalidCharacter.withArguments = func(text string) LocatableDiagnostic {
		return newLocatable(&InvalidCharacter.Code, []any{text})
	}
	InvalidKey.withArguments = func(keyType string) LocatableDiagnostic {
		return newLocatable(&InvalidKey.Code, []any{keyType})
	}
	InvalidParameterStyle.withArguments = func(validStyles string) LocatableDiagnostic {
		return newLocatable(&InvalidParameterStyle.Code, []any{validStyles})
	}
	InvalidValue.withArguments = func(key, expectedType, actualType string) LocatableDiagnostic {
		return newLocatable(&InvalidValue.Code, []any{key, expectedType, actualType})
	}
	InvalidValueOneOf.withArguments = func(key, allowedValues string) LocatableDiagnostic {
		return newLocatable(&InvalidValueOneOf.Code, []any{key, allowedValues})
	}
	MissingKey.withArguments = func(key string) LocatableDiagnostic {
		return newLocatable(&MissingKey.Code, []any{key})
	}
	MissingOneOfMultipleKeys.withArguments = func(validKeys string) LocatableDiagnostic {
		return newLocatable(&MissingOneOfMultipleKeys.Code, []any{validKeys})
	}
	MissingToken.withArguments = func(validKinds string) LocatableDiagnostic {
		return newLocatable(&MissingToken.Code, []any{validKinds})
	}
	UndefinedVariable.withArguments = func(key string) LocatableDiagnostic {
		return newLocatable(&UndefinedVariable.Code, []any{key})
	}
	UnexpectedTransformSetToken.withArguments = func(tokenKind string) LocatableDiagnostic {
		return newLocatable(&UnexpectedTransformSetToken.Code, []any{tokenKind})
	}
	UnknownAccessor.withArguments = func(accessor string) LocatableDiagnostic {
		return newLocatable(&UnknownAccessor.Code, []any{accessor})
	}
	UnsupportedKey.withArguments = func(key string) LocatableDiagnostic {
		return newLocatable(&UnsupportedKey.Code, []any{key})
	}
	WrongToken.withArguments = func(validKinds, actualKind string) LocatableDiagnostic {
		return newLocatable(&WrongToken.Code, []any{validKinds, actualKind})
	}
	YamlSyntaxError.withArguments = func(message string) LocatableDiagnostic {
		return newLocatable(&YamlSyntaxError.Code, []any{message})
	}
}
