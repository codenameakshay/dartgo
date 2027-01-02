package diagnostic

// Codes that Dart 3.14 removed. Older SDKs still report them.

var DeprecatedNewInCommentReference = &Code{Name: "deprecated_new_in_comment_reference", Problem: "Using the 'new' keyword in a comment reference is deprecated.", Correction: "Try referring to a constructor by its name.", Type: TypeStaticWarning, HasPublishedDocs: true}

var DocImportCannotHaveCombinators = &Code{Name: "doc_import_cannot_have_combinators", Problem: "Doc imports can't have show or hide combinators.", Correction: "Try removing the combinator.", Type: TypeStaticWarning, HasPublishedDocs: true}

var DocImportCannotHavePrefix = &Code{Name: "doc_import_cannot_have_prefix", Problem: "Doc imports can't have prefixes.", Correction: "Try removing the prefix.", Type: TypeStaticWarning, HasPublishedDocs: true}

var NonConstantAnnotationConstructor = &Code{Name: "non_constant_annotation_constructor", Problem: "Annotation creation can only call a const constructor.", Type: TypeCompileTimeError, HasPublishedDocs: true}

var UndefinedAnnotationCode = &Code{Name: "undefined_annotation", Problem: "Undefined name '{0}' used as an annotation.", Correction: "Try defining the name or importing it from another library.", Type: TypeCompileTimeError, NumParameters: 1, HasPublishedDocs: true, IsUnresolvedIdentifier: true}

// UndefinedAnnotation takes the undefined name.
func UndefinedAnnotation(name string) LocatableDiagnostic {
	return newLocatable(UndefinedAnnotationCode, []any{name})
}
