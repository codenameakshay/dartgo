// Port of diagnostic_g.dart.

package diag

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

var AbstractClassMember *Message = NewMessageCode("AbstractClassMember", "Members of classes can't be declared to be 'abstract'.", "Try removing the 'abstract' keyword. You can add the 'abstract' keyword before the class declaration.")

var AbstractExtensionField *Message = NewMessageCode("AbstractExtensionField", "Extension fields can't be declared 'abstract'.", "Try removing the 'abstract' keyword.")

var AbstractExternalField *Message = NewMessageCode("AbstractExternalField", "Fields can't be declared both 'abstract' and 'external'.", "Try removing the 'abstract' or 'external' keyword.")

var AbstractFinalBaseClass *Message = NewMessageCode("AbstractFinalBaseClass", "An 'abstract' class can't be declared as both 'final' and 'base'.", "Try removing either the 'final' or 'base' keyword.")

var AbstractFinalInterfaceClass *Message = NewMessageCode("AbstractFinalInterfaceClass", "An 'abstract' class can't be declared as both 'final' and 'interface'.", "Try removing either the 'final' or 'interface' keyword.")

var AbstractLateField *Message = NewMessageCode("AbstractLateField", "Abstract fields cannot be late.", "Try removing the 'abstract' or 'late' keyword.")

var AbstractNotSync *Message = NewMessageCode("AbstractNotSync", "Abstract methods can't use 'async', 'async*', or 'sync*'.", "")

var AbstractSealedClass *Message = NewMessageCode("AbstractSealedClass", "A 'sealed' class can't be marked 'abstract' because it's already implicitly abstract.", "Try removing the 'abstract' keyword.")

var AbstractStaticField *Message = NewMessageCode("AbstractStaticField", "Static fields can't be declared 'abstract'.", "Try removing the 'abstract' or 'static' keyword.")

var AnnotationOnTypeArgument *Message = NewMessageCode("AnnotationOnTypeArgument", "Type arguments can't have annotations because they aren't declarations.", "")

var AnonymousMethodWrongParameterList *Message = NewMessageCode("AnonymousMethodWrongParameterList", "An anonymous method with a parameter list must have exactly one required, positional parameter.", "Try removing the parameter list, or changing it to have exactly one required positional parameter.")

var AsciiControlCharacter *Template[func(character int) *Message]

func withArgumentsAsciiControlCharacter(character int) *Message {
	var character_0 string = CodePointToUnicode(character)
	return NewMessage(AsciiControlCharacter, "The control character "+character_0+" can only be used in strings and comments.", "", []Arg{{"character", character}})
}

var AssertAsExpression *Message = NewMessageCode("AssertAsExpression", "`assert` can't be used as an expression.", "")

var AssignmentToPrimaryConstructorParameter *Message = NewMessageCode("AssignmentToPrimaryConstructorParameter", "A primary constructor parameter can't be assigned to in an initializer.", "Try removing the assignment.")

var AugmentationExtendsClauseAlreadyPresent *Message = NewMessageCode("AugmentationExtendsClauseAlreadyPresent", "The augmentation has an 'extends' clause, but an augmentation target already includes an 'extends' clause and it isn't allowed to be repeated or changed.", "Try removing the 'extends' clause, either here or in the augmentation target.")

var AwaitAsIdentifier *Message = NewMessageCode("AwaitAsIdentifier", "'await' can't be used as an identifier in 'async', 'async*', or 'sync*' methods.", "")

var AwaitForNotAsync *Message = NewMessageCode("AwaitForNotAsync", "The asynchronous for-in can only be used in functions marked with 'async' or 'async*'.", "Try marking the function body with either 'async' or 'async*', or removing the 'await' before the for loop.")

var AwaitNotAsync *Message = NewMessageCode("AwaitNotAsync", "'await' can only be used in 'async' or 'async*' methods.", "")

var BaseEnum *Message = NewMessageCode("BaseEnum", "Enums can't be declared to be 'base'.", "Try removing the keyword 'base'.")

var BinaryOperatorWrittenOut *Template[func(actualOperator string, expectedOperator string) *Message]

func withArgumentsBinaryOperatorWrittenOut(actualOperator string, expectedOperator string) *Message {
	var actualOperator_0 string = ValidateString(actualOperator)
	var expectedOperator_0 string = ValidateString(expectedOperator)
	return NewMessage(BinaryOperatorWrittenOut, "Binary operator '"+actualOperator_0+"' is written as '"+expectedOperator_0+"' instead of the written out word.", "Try replacing '"+actualOperator_0+"' with '"+expectedOperator_0+"'.", []Arg{{"actualOperator", actualOperator}, {"expectedOperator", expectedOperator}})
}

var BreakOutsideOfLoop *Message = NewMessageCode("BreakOutsideOfLoop", "A break statement can't be used outside of a loop or switch statement.", "Try removing the break statement.")

var BuiltInIdentifierAsType *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsBuiltInIdentifierAsType(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(BuiltInIdentifierAsType, "The built-in identifier '"+lexeme_0+"' can't be used as a type.", "", []Arg{{"lexeme", lexeme}})
}

var BuiltInIdentifierInDeclaration *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsBuiltInIdentifierInDeclaration(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(BuiltInIdentifierInDeclaration, "Can't use '"+lexeme_0+"' as a name here.", "", []Arg{{"lexeme", lexeme}})
}

var CatchSyntax *Message = NewMessageCode("CatchSyntax", "'catch' must be followed by '(identifier)' or '(identifier, identifier)'.", "No types are needed, the first is given by 'on', the second is always 'StackTrace'.")

var CatchSyntaxExtraParameters *Message = NewMessageCode("CatchSyntaxExtraParameters", "'catch' must be followed by '(identifier)' or '(identifier, identifier)'.", "No types are needed, the first is given by 'on', the second is always 'StackTrace'.")

var ClassInClass *Message = NewMessageCode("ClassInClass", "Classes can't be declared inside other classes.", "Try moving the class to the top-level.")

var ColonInPlaceOfIn *Message = NewMessageCode("ColonInPlaceOfIn", "For-in loops use 'in' rather than a colon.", "Try replacing the colon with the keyword 'in'.")

var ConflictingModifiers *Template[func(earlierModifier string, modifier string) *Message]

func withArgumentsConflictingModifiers(earlierModifier string, modifier string) *Message {
	var modifier_0 string = ValidateString(modifier)
	var earlierModifier_0 string = ValidateString(earlierModifier)
	return NewMessage(ConflictingModifiers, "Members can't be declared to be both '"+modifier_0+"' and '"+earlierModifier_0+"'.", "Try removing one of the keywords.", []Arg{{"modifier", modifier}, {"earlierModifier", earlierModifier}})
}

var ConstAndFinal *Message = NewMessageCode("ConstAndFinal", "Members can't be declared to be both 'const' and 'final'.", "Try removing either the 'const' or 'final' keyword.")

var ConstClass *Message = NewMessageCode("ConstClass", "Classes can't be declared to be 'const'.", "Try removing the 'const' keyword. If you're trying to indicate that instances of the class can be constants, place the 'const' keyword on  the class' constructor(s).")

var ConstConstructorWithBody *Message = NewMessageCode("ConstConstructorWithBody", "A const constructor can't have a body.", "Try removing either the 'const' keyword or the body.")

var ConstFactory *Message = NewMessageCode("ConstFactory", "Only redirecting factory constructors can be declared to be 'const'.", "Try removing the 'const' keyword, or replacing the body with '=' followed by a valid target.")

var ConstFieldWithoutInitializer *Template[func(name string) *Message]

func withArgumentsConstFieldWithoutInitializer(name string) *Message {
	var name_0 string = ValidateAndDemangleName(name)
	return NewMessage(ConstFieldWithoutInitializer, "The const variable '"+name_0+"' must be initialized.", "Try adding an initializer ('= expression') to the declaration.", []Arg{{"name", name}})
}

var ConstMethod *Message = NewMessageCode("ConstMethod", "Getters, setters and methods can't be declared to be 'const'.", "Try removing the 'const' keyword.")

var ConstWithoutPrimaryConstructor *Message = NewMessageCode("ConstWithoutPrimaryConstructor", "'const' can only be used together with a primary constructor declaration.", "Try removing the 'const' keyword or adding a primary constructor declaration.")

var ConstructorWithReturnType *Message = NewMessageCode("ConstructorWithReturnType", "Constructors can't have a return type.", "Try removing the return type.")

var ConstructorWithTypeArguments *Message = NewMessageCode("ConstructorWithTypeArguments", "A constructor invocation can't have type arguments after the constructor name.", "Try removing the type arguments or placing them after the class name.")

var ConstructorWithTypeParameters *Message = NewMessageCode("ConstructorWithTypeParameters", "Constructors can't have type parameters.", "Try removing the type parameters.")

var ConstructorWithWrongName *Message = NewMessageCode("ConstructorWithWrongName", "The name of a constructor must match the name of the enclosing class.", "")

var ContinueOutsideOfLoop *Message = NewMessageCode("ContinueOutsideOfLoop", "A continue statement can't be used outside of a loop or switch statement.", "Try removing the continue statement.")

var ContinueWithoutLabelInCase *Message = NewMessageCode("ContinueWithoutLabelInCase", "A continue statement in a switch statement must have a label as a target.", "Try adding a label associated with one of the case clauses to the continue statement.")

var CovariantAndStatic *Message = NewMessageCode("CovariantAndStatic", "Members can't be declared to be both 'covariant' and 'static'.", "Try removing either the 'covariant' or 'static' keyword.")

var CovariantMember *Message = NewMessageCode("CovariantMember", "Getters, setters and methods can't be declared to be 'covariant'.", "Try removing the 'covariant' keyword.")

var DefaultInSwitchExpression *Message = NewMessageCode("DefaultInSwitchExpression", "A switch expression may not use the `default` keyword.", "Try replacing `default` with `_`.")

var DeferredAfterPrefix *Message = NewMessageCode("DeferredAfterPrefix", "The deferred keyword should come immediately before the prefix ('as' clause).", "Try moving the deferred keyword before the prefix.")

var DirectiveAfterDeclaration *Message = NewMessageCode("DirectiveAfterDeclaration", "Directives must appear before any declarations.", "Try moving the directive before any declarations.")

var DuplicateDeferred *Message = NewMessageCode("DuplicateDeferred", "An import directive can only have one 'deferred' keyword.", "Try removing all but one 'deferred' keyword.")

var DuplicateLabelInSwitchStatement *Template[func(labelName string) *Message]

func withArgumentsDuplicateLabelInSwitchStatement(labelName string) *Message {
	var labelName_0 string = ValidateAndDemangleName(labelName)
	return NewMessage(DuplicateLabelInSwitchStatement, "The label '"+labelName_0+"' was already used in this switch statement.", "Try choosing a different name for this label.", []Arg{{"labelName", labelName}})
}

var DuplicatePrefix *Message = NewMessageCode("DuplicatePrefix", "An import directive can only have one prefix ('as' clause).", "Try removing all but one prefix.")

var DuplicatedModifier *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsDuplicatedModifier(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(DuplicatedModifier, "The modifier '"+lexeme_0+"' was already specified.", "Try removing all but one occurrence of the modifier.", []Arg{{"lexeme", lexeme}})
}

var EmptyNamedParameterList *Message = NewMessageCode("EmptyNamedParameterList", "Named parameter lists cannot be empty.", "Try adding a named parameter to the list.")

var EmptyOptionalParameterList *Message = NewMessageCode("EmptyOptionalParameterList", "Optional parameter lists cannot be empty.", "Try adding an optional parameter to the list.")

var EmptyRecordTypeNamedFieldsList *Message = NewMessageCode("EmptyRecordTypeNamedFieldsList", "The list of named fields in a record type can't be empty.", "Try adding a named field to the list.")

var Encoding *Message = NewMessageCode("Encoding", "Unable to decode bytes as UTF-8.", "")

var EnumInClass *Message = NewMessageCode("EnumInClass", "Enums can't be declared inside classes.", "Try moving the enum to the top-level.")

var EqualityCannotBeEqualityOperand *Message = NewMessageCode("EqualityCannotBeEqualityOperand", "A comparison expression can't be an operand of another comparison expression.", "Try putting parentheses around one of the comparisons.")

var ExpectedAfterButGot *Template[func(expected string) *Message]

func withArgumentsExpectedAfterButGot(expected string) *Message {
	var expected_0 string = ValidateString(expected)
	return NewMessage(ExpectedAfterButGot, "Expected '"+expected_0+"' after this.", "", []Arg{{"expected", expected}})
}

var ExpectedAnInitializer *Message = NewMessageCode("ExpectedAnInitializer", "Expected an initializer.", "")

var ExpectedBody *Message = NewMessageCode("ExpectedBody", "Expected a function body or '=>'.", "Try adding {}.")

var ExpectedButGot *Template[func(expected string) *Message]

func withArgumentsExpectedButGot(expected string) *Message {
	var expected_0 string = ValidateString(expected)
	return NewMessage(ExpectedButGot, "Expected '"+expected_0+"' before this.", "", []Arg{{"expected", expected}})
}

var ExpectedButGot2 *Template[func(expected string, expected2 string) *Message]

func withArgumentsExpectedButGot2(expected string, expected2 string) *Message {
	var expected_0 string = ValidateString(expected)
	var expected2_0 string = ValidateString(expected2)
	return NewMessage(ExpectedButGot2, "Expected '"+expected_0+"' or '"+expected2_0+"' before this.", "", []Arg{{"expected", expected}, {"expected2", expected2}})
}

var ExpectedCatchClauseBody *Message = NewMessageCode("ExpectedCatchClauseBody", "A catch clause must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedClassBody *Message = NewMessageCode("ExpectedClassBody", "A class declaration must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedClassMember *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedClassMember(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedClassMember, "Expected a class member, but got '"+lexeme_0+"'.", "", []Arg{{"lexeme", lexeme}})
}

var ExpectedDeclaration *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedDeclaration(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedDeclaration, "Expected a declaration, but got '"+lexeme_0+"'.", "", []Arg{{"lexeme", lexeme}})
}

var ExpectedElseOrComma *Message = NewMessageCode("ExpectedElseOrComma", "Expected 'else' or comma.", "")

var ExpectedEnumBody *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedEnumBody(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedEnumBody, "Expected a enum body, but got '"+lexeme_0+"'.", "An enum definition must have a body with at least one constant name.", []Arg{{"lexeme", lexeme}})
}

var ExpectedExtensionBody *Message = NewMessageCode("ExpectedExtensionBody", "An extension declaration must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedExtensionTypeBody *Message = NewMessageCode("ExpectedExtensionTypeBody", "An extension type declaration must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedFinallyClauseBody *Message = NewMessageCode("ExpectedFinallyClauseBody", "A finally clause must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedFunctionBody *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedFunctionBody(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedFunctionBody, "Expected a function body, but got '"+lexeme_0+"'.", "", []Arg{{"lexeme", lexeme}})
}

var ExpectedHexDigit *Message = NewMessageCode("ExpectedHexDigit", "A hex digit (0-9 or A-F) must follow '0x'.", "")

var ExpectedIdentifier *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedIdentifier(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedIdentifier, "Expected an identifier, but got '"+lexeme_0+"'.", "Try inserting an identifier before '"+lexeme_0+"'.", []Arg{{"lexeme", lexeme}})
}

var ExpectedIdentifierButGotKeyword *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedIdentifierButGotKeyword(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedIdentifierButGotKeyword, "'"+lexeme_0+"' can't be used as an identifier because it's a keyword.", "Try renaming this to be an identifier that isn't a keyword.", []Arg{{"lexeme", lexeme}})
}

var ExpectedInstead *Template[func(expected string) *Message]

func withArgumentsExpectedInstead(expected string) *Message {
	var expected_0 string = ValidateString(expected)
	return NewMessage(ExpectedInstead, "Expected '"+expected_0+"' instead of this.", "", []Arg{{"expected", expected}})
}

var ExpectedMixinBody *Message = NewMessageCode("ExpectedMixinBody", "A mixin declaration must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedStatement *Message = NewMessageCode("ExpectedStatement", "Expected a statement.", "")

var ExpectedString *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedString(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedString, "Expected a String, but got '"+lexeme_0+"'.", "", []Arg{{"lexeme", lexeme}})
}

var ExpectedSwitchExpressionBody *Message = NewMessageCode("ExpectedSwitchExpressionBody", "A switch expression must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedSwitchStatementBody *Message = NewMessageCode("ExpectedSwitchStatementBody", "A switch statement must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedToken *Template[func(expected string) *Message]

func withArgumentsExpectedToken(expected string) *Message {
	var expected_0 string = ValidateString(expected)
	return NewMessage(ExpectedToken, "Expected to find '"+expected_0+"'.", "", []Arg{{"expected", expected}})
}

var ExpectedTryStatementBody *Message = NewMessageCode("ExpectedTryStatementBody", "A try statement must have a body, even if it is empty.", "Try adding an empty body.")

var ExpectedType *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExpectedType(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExpectedType, "Expected a type, but got '"+lexeme_0+"'.", "", []Arg{{"lexeme", lexeme}})
}

var ExperimentNotEnabled *Template[func(enabledVersion string, featureName string) *Message]

func withArgumentsExperimentNotEnabled(enabledVersion string, featureName string) *Message {
	var featureName_0 string = ValidateString(featureName)
	var enabledVersion_0 string = ValidateString(enabledVersion)
	return NewMessage(ExperimentNotEnabled, "This requires the '"+featureName_0+"' language feature to be enabled.", "Try updating your pubspec.yaml to set the minimum SDK constraint to "+enabledVersion_0+" or higher, and running 'pub get'.", []Arg{{"featureName", featureName}, {"enabledVersion", enabledVersion}})
}

var ExperimentNotEnabledOffByDefault *Template[func(featureName string) *Message]

func withArgumentsExperimentNotEnabledOffByDefault(featureName string) *Message {
	var featureName_0 string = ValidateString(featureName)
	return NewMessage(ExperimentNotEnabledOffByDefault, "This requires the experimental '"+featureName_0+"' language feature to be enabled.", "Try passing the '--enable-experiment="+featureName_0+"' command line option.", []Arg{{"featureName", featureName}})
}

var ExportAfterPart *Message = NewMessageCode("ExportAfterPart", "Export directives must precede part directives.", "Try moving the export directives before the part directives.")

var ExtensionAugmentationHasOnClause *Message = NewMessageCode("ExtensionAugmentationHasOnClause", "Extension augmentations can't have 'on' clauses.", "Try removing the 'on' clause.")

var ExtensionAugmentationWithoutName *Message = NewMessageCode("ExtensionAugmentationWithoutName", "An extension augmentation must have a name.", "Try adding the name of the extension to augment.")

var ExtensionDeclaresAbstractMember *Message = NewMessageCode("ExtensionDeclaresAbstractMember", "Extensions can't declare abstract members.", "Try providing an implementation for the member.")

var ExtensionDeclaresConstructor *Message = NewMessageCode("ExtensionDeclaresConstructor", "Extensions can't declare constructors.", "Try removing the constructor declaration.")

var ExtensionDeclaresInstanceField *Message = NewMessageCode("ExtensionDeclaresInstanceField", "Extensions can't declare instance fields", "Try removing the field declaration or making it a static field")

var ExtensionPrimaryConstructor *Message = NewMessageCode("ExtensionPrimaryConstructor", "Extensions can't have primary constructors.", "Try removing the primary constructor or changing the extension to an extension type.")

var ExtensionTypeAugmentationSpecifiesRepresentationField *Message = NewMessageCode("ExtensionTypeAugmentationSpecifiesRepresentationField", "An extension type augmentation can't specify a representation field.", "Try removing the representation field.")

var ExtensionTypeDeclaresInstanceField *Message = NewMessageCode("ExtensionTypeDeclaresInstanceField", "Extension types can't declare instance fields", "Try removing the field declaration or making it a static field")

var ExtensionTypeExtends *Message = NewMessageCode("ExtensionTypeExtends", "An extension type declaration can't have an 'extends' clause.", "Try removing the 'extends' clause or replacing the 'extends' with 'implements'.")

var ExtensionTypeWith *Message = NewMessageCode("ExtensionTypeWith", "An extension type declaration can't have a 'with' clause.", "Try removing the 'with' clause or replacing the 'with' with 'implements'.")

var ExtensionTypeWithAbstractMember *Template[func(extensionTypeName string, methodName string) *Message]

func withArgumentsExtensionTypeWithAbstractMember(extensionTypeName string, methodName string) *Message {
	var methodName_0 string = ValidateString(methodName)
	var extensionTypeName_0 string = ValidateString(extensionTypeName)
	return NewMessage(ExtensionTypeWithAbstractMember, "'"+methodName_0+"' must have a method body because '"+extensionTypeName_0+"' is an extension type.", "Try adding a body to '"+methodName_0+"'.", []Arg{{"methodName", methodName}, {"extensionTypeName", extensionTypeName}})
}

var ExternalClass *Message = NewMessageCode("ExternalClass", "Classes can't be declared to be 'external'.", "Try removing the keyword 'external'.")

var ExternalConstructorWithFieldInitializers *Message = NewMessageCode("ExternalConstructorWithFieldInitializers", "An external constructor can't initialize fields.", "Try removing the field initializers, or removing the keyword 'external'.")

var ExternalConstructorWithInitializer *Message = NewMessageCode("ExternalConstructorWithInitializer", "An external constructor can't have any initializers.", "")

var ExternalEnum *Message = NewMessageCode("ExternalEnum", "Enums can't be declared to be 'external'.", "Try removing the keyword 'external'.")

var ExternalFactoryRedirection *Message = NewMessageCode("ExternalFactoryRedirection", "A redirecting factory can't be external.", "Try removing the 'external' modifier.")

var ExternalFactoryWithBody *Message = NewMessageCode("ExternalFactoryWithBody", "External factories can't have a body.", "Try removing the body of the factory, or removing the keyword 'external'.")

var ExternalLateField *Message = NewMessageCode("ExternalLateField", "External fields cannot be late.", "Try removing the 'external' or 'late' keyword.")

var ExternalMethodWithBody *Message = NewMessageCode("ExternalMethodWithBody", "An external or native method can't have a body.", "")

var ExternalTypedef *Message = NewMessageCode("ExternalTypedef", "Typedefs can't be declared to be 'external'.", "Try removing the keyword 'external'.")

var ExtraneousModifier *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExtraneousModifier(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExtraneousModifier, "Can't have modifier '"+lexeme_0+"' here.", "Try removing '"+lexeme_0+"'.", []Arg{{"lexeme", lexeme}})
}

var ExtraneousModifierInExtension *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExtraneousModifierInExtension(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExtraneousModifierInExtension, "Can't have modifier '"+lexeme_0+"' in an extension.", "Try removing '"+lexeme_0+"'.", []Arg{{"lexeme", lexeme}})
}

var ExtraneousModifierInExtensionType *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExtraneousModifierInExtensionType(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExtraneousModifierInExtensionType, "Can't have modifier '"+lexeme_0+"' in an extension type.", "Try removing '"+lexeme_0+"'.", []Arg{{"lexeme", lexeme}})
}

var ExtraneousModifierInPrimaryConstructor *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsExtraneousModifierInPrimaryConstructor(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(ExtraneousModifierInPrimaryConstructor, "Can't have modifier '"+lexeme_0+"' in a primary constructor.", "Try removing '"+lexeme_0+"'.", []Arg{{"lexeme", lexeme}})
}

var FactoryConstructorNewName *Message = NewMessageCode("FactoryConstructorNewName", "Factory constructors can't be named 'new'.", "Try removing the 'new' keyword or changing it to a different name.")

var FactoryNotSync *Message = NewMessageCode("FactoryNotSync", "Factory bodies can't use 'async', 'async*', or 'sync*'.", "")

var FactoryTopLevelDeclaration *Message = NewMessageCode("FactoryTopLevelDeclaration", "Top-level declarations can't be declared to be 'factory'.", "Try removing the keyword 'factory'.")

var FastaCLIArgumentRequired *Template[func(argumentName string) *Message]

func withArgumentsFastaCLIArgumentRequired(argumentName string) *Message {
	var argumentName_0 string = ValidateAndDemangleName(argumentName)
	return NewMessage(FastaCLIArgumentRequired, "Expected value after '"+argumentName_0+"'.", "", []Arg{{"argumentName", argumentName}})
}

var FieldInitializedInDeclarationAndInitializerOfPrimaryConstructor *Message = NewMessageCode("FieldInitializedInDeclarationAndInitializerOfPrimaryConstructor", "Fields can't be initialized in both the primary constructor and at their declaration.", "Try removing one of the initializations.")

var FieldInitializedInDeclarationAndParameterOfPrimaryConstructor *Message = NewMessageCode("FieldInitializedInDeclarationAndParameterOfPrimaryConstructor", "Fields can't be initialized in both the primary constructor parameter list and at their declaration.", "Try removing one of the initializations.")

var FieldInitializedOutsideDeclaringClass *Message = NewMessageCode("FieldInitializedOutsideDeclaringClass", "A field can only be initialized in its declaring class", "Try passing a value into the superclass constructor, or moving the initialization into the constructor body.")

var FieldInitializerOutsideConstructor *Message = NewMessageCode("FieldInitializerOutsideConstructor", "Field formal parameters can only be used in a constructor.", "Try removing 'this.'.")

var FinalAndCovariant *Message = NewMessageCode("FinalAndCovariant", "Members can't be declared to be both 'final' and 'covariant'.", "Try removing either the 'final' or 'covariant' keyword.")

var FinalAndCovariantLateWithInitializer *Message = NewMessageCode("FinalAndCovariantLateWithInitializer", "Members marked 'late' with an initializer can't be declared to be both 'final' and 'covariant'.", "Try removing either the 'final' or 'covariant' keyword, or removing the initializer.")

var FinalAndVar *Message = NewMessageCode("FinalAndVar", "Members can't be declared to be both 'final' and 'var'.", "Try removing the keyword 'var'.")

var FinalEnum *Message = NewMessageCode("FinalEnum", "Enums can't be declared to be 'final'.", "Try removing the keyword 'final'.")

var FinalFieldWithoutInitializer *Template[func(name string) *Message]

func withArgumentsFinalFieldWithoutInitializer(name string) *Message {
	var name_0 string = ValidateAndDemangleName(name)
	return NewMessage(FinalFieldWithoutInitializer, "The final variable '"+name_0+"' must be initialized.", "Try adding an initializer ('= expression') to the declaration.", []Arg{{"name", name}})
}

var FinalMixin *Message = NewMessageCode("FinalMixin", "A mixin can't be declared 'final'.", "Try removing the 'final' keyword.")

var FinalMixinClass *Message = NewMessageCode("FinalMixinClass", "A mixin class can't be declared 'final'.", "Try removing the 'final' keyword.")

var FunctionTypeDefaultValue *Message = NewMessageCode("FunctionTypeDefaultValue", "Can't have a default value in a function type.", "")

var FunctionTypedParameterVar *Message = NewMessageCode("FunctionTypedParameterVar", "Function-typed parameters can't specify 'const', 'final' or 'var' in place of a return type.", "Try replacing the keyword with a return type.")

var GeneratorReturnsValue *Message = NewMessageCode("GeneratorReturnsValue", "'sync*' and 'async*' can't return a value.", "")

var GetterConstructor *Message = NewMessageCode("GetterConstructor", "Constructors can't be a getter.", "Try removing 'get'.")

var GetterWithFormals *Message = NewMessageCode("GetterWithFormals", "A getter can't have formal parameters.", "Try removing '(...)'.")

var IllegalAssignmentToNonAssignable *Message = NewMessageCode("IllegalAssignmentToNonAssignable", "Illegal assignment to non-assignable expression.", "")

var IllegalPatternAssignmentVariableName *Template[func(variableName *scanner.Token) *Message]

func withArgumentsIllegalPatternAssignmentVariableName(variableName *scanner.Token) *Message {
	var variableName_0 string = TokenToLexeme(variableName)
	return NewMessage(IllegalPatternAssignmentVariableName, "A variable assigned by a pattern assignment can't be named '"+variableName_0+"'.", "Choose a different name.", []Arg{{"variableName", variableName}})
}

var IllegalPatternIdentifierName *Template[func(identifier *scanner.Token) *Message]

func withArgumentsIllegalPatternIdentifierName(identifier *scanner.Token) *Message {
	var identifier_0 string = TokenToLexeme(identifier)
	return NewMessage(IllegalPatternIdentifierName, "A pattern can't refer to an identifier named '"+identifier_0+"'.", "Match the identifier using '==", []Arg{{"identifier", identifier}})
}

var IllegalPatternVariableName *Template[func(variableName *scanner.Token) *Message]

func withArgumentsIllegalPatternVariableName(variableName *scanner.Token) *Message {
	var variableName_0 string = TokenToLexeme(variableName)
	return NewMessage(IllegalPatternVariableName, "The variable declared by a variable pattern can't be named '"+variableName_0+"'.", "Choose a different name.", []Arg{{"variableName", variableName}})
}

var ImplementsBeforeExtends *Message = NewMessageCode("ImplementsBeforeExtends", "The extends clause must be before the implements clause.", "Try moving the extends clause before the implements clause.")

var ImplementsBeforeOn *Message = NewMessageCode("ImplementsBeforeOn", "The on clause must be before the implements clause.", "Try moving the on clause before the implements clause.")

var ImplementsBeforeWith *Message = NewMessageCode("ImplementsBeforeWith", "The with clause must be before the implements clause.", "Try moving the with clause before the implements clause.")

var ImportAfterPart *Message = NewMessageCode("ImportAfterPart", "Import directives must precede part directives.", "Try moving the import directives before the part directives.")

var InitializedVariableInForEach *Message = NewMessageCode("InitializedVariableInForEach", "The loop variable in a for-each loop can't be initialized.", "Try removing the initializer, or using a different kind of loop.")

var InitializingDeclaringParameter *Message = NewMessageCode("InitializingDeclaringParameter", "Declaring parameters can't be initializing.", "Try removing the `this.` prefix or making the parameter non-declaring.")

var InterfaceEnum *Message = NewMessageCode("InterfaceEnum", "Enums can't be declared to be 'interface'.", "Try removing the keyword 'interface'.")

var InterfaceMixin *Message = NewMessageCode("InterfaceMixin", "A mixin can't be declared 'interface'.", "Try removing the 'interface' keyword.")

var InterfaceMixinClass *Message = NewMessageCode("InterfaceMixinClass", "A mixin class can't be declared 'interface'.", "Try removing the 'interface' keyword.")

var InternalProblemStackNotEmpty *Template[func(stackContents string, typeName string) *Message]

func withArgumentsInternalProblemStackNotEmpty(stackContents string, typeName string) *Message {
	var typeName_0 string = ValidateAndDemangleName(typeName)
	var stackContents_0 string = ValidateString(stackContents)
	return NewMessage(InternalProblemStackNotEmpty, typeName_0+".stack isn't empty:\n  "+stackContents_0, "", []Arg{{"typeName", typeName}, {"stackContents", stackContents}})
}

var InternalProblemUnhandled *Template[func(what string, where string) *Message]

func withArgumentsInternalProblemUnhandled(what string, where string) *Message {
	var what_0 string = ValidateString(what)
	var where_0 string = ValidateString(where)
	return NewMessage(InternalProblemUnhandled, "Unhandled "+what_0+" in "+where_0+".", "", []Arg{{"what", what}, {"where", where}})
}

var InternalProblemUnsupported *Template[func(operation string) *Message]

func withArgumentsInternalProblemUnsupported(operation string) *Message {
	var operation_0 string = ValidateAndDemangleName(operation)
	return NewMessage(InternalProblemUnsupported, "Unsupported operation: '"+operation_0+"'.", "", []Arg{{"operation", operation}})
}

var InterpolationInUri *Message = NewMessageCode("InterpolationInUri", "Can't use string interpolation in a URI.", "")

var InvalidAwaitFor *Message = NewMessageCode("InvalidAwaitFor", "The keyword 'await' isn't allowed for a normal 'for' statement.", "Try removing the keyword, or use a for-each statement.")

var InvalidCodePoint *Message = NewMessageCode("InvalidCodePoint", "The escape sequence starting with '\\u' isn't a valid code point.", "")

var InvalidConstantPatternBinary *Template[func(operatorName string) *Message]

func withArgumentsInvalidConstantPatternBinary(operatorName string) *Message {
	var operatorName_0 string = ValidateAndDemangleName(operatorName)
	return NewMessage(InvalidConstantPatternBinary, "The binary operator "+operatorName_0+" is not supported as a constant pattern.", "Try wrapping the expression in 'const ( ... )'.", []Arg{{"operatorName", operatorName}})
}

var InvalidConstantPatternConstPrefix *Message = NewMessageCode("InvalidConstantPatternConstPrefix", "The expression can't be prefixed by 'const' to form a constant pattern.", "Try wrapping the expression in 'const ( ... )' instead.")

var InvalidConstantPatternDuplicateConst *Message = NewMessageCode("InvalidConstantPatternDuplicateConst", "Duplicate 'const' keyword in constant expression.", "Try removing one of the 'const' keywords.")

var InvalidConstantPatternEmptyRecordLiteral *Message = NewMessageCode("InvalidConstantPatternEmptyRecordLiteral", "The empty record literal is not supported as a constant pattern.", "")

var InvalidConstantPatternGeneric *Message = NewMessageCode("InvalidConstantPatternGeneric", "This expression is not supported as a constant pattern.", "Try wrapping the expression in 'const ( ... )'.")

var InvalidConstantPatternNegation *Message = NewMessageCode("InvalidConstantPatternNegation", "Only negation of a numeric literal is supported as a constant pattern.", "Try wrapping the expression in 'const ( ... )'.")

var InvalidConstantPatternUnary *Template[func(operatorName string) *Message]

func withArgumentsInvalidConstantPatternUnary(operatorName string) *Message {
	var operatorName_0 string = ValidateAndDemangleName(operatorName)
	return NewMessage(InvalidConstantPatternUnary, "The unary operator "+operatorName_0+" is not supported as a constant pattern.", "Try wrapping the expression in 'const ( ... )'.", []Arg{{"operatorName", operatorName}})
}

var InvalidCovariantModifierInPrimaryConstructor *Message = NewMessageCode("InvalidCovariantModifierInPrimaryConstructor", "The 'covariant' modifier can only be used on non-final declaring parameters.", "Try removing 'covariant'.")

var InvalidEscapeStarted *Message = NewMessageCode("InvalidEscapeStarted", "The string '\\' can't stand alone.", "Try adding another backslash (\\) to escape the '\\'.")

var InvalidHexEscape *Message = NewMessageCode("InvalidHexEscape", "An escape sequence starting with '\\x' must be followed by 2 hexadecimal digits.", "")

var InvalidInitializer *Message = NewMessageCode("InvalidInitializer", "Not a valid initializer.", "To initialize a field, use the syntax 'name = value'.")

var InvalidInlineFunctionType *Message = NewMessageCode("InvalidInlineFunctionType", "Inline function types cannot be used for parameters in a generic function type.", "Try changing the inline function type (as in 'int f()') to a prefixed function type using the `Function` keyword (as in 'int Function() f').")

var InvalidInsideUnaryPattern *Message = NewMessageCode("InvalidInsideUnaryPattern", "This pattern cannot appear inside a unary pattern (cast pattern, null check pattern, or null assert pattern) without parentheses.", "Try combining into a single pattern if possible, or enclose the inner pattern in parentheses.")

var InvalidOperator *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsInvalidOperator(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(InvalidOperator, "The string '"+lexeme_0+"' isn't a user-definable operator.", "", []Arg{{"lexeme", lexeme}})
}

var InvalidSuperInInitializer *Message = NewMessageCode("InvalidSuperInInitializer", "Can only use 'super' in an initializer for calling the superclass constructor (e.g. 'super()' or 'super.namedConstructor()')", "")

var InvalidSyncModifier *Message = NewMessageCode("InvalidSyncModifier", "Invalid modifier 'sync'.", "Try replacing 'sync' with 'sync*'.")

var InvalidThisInInitializer *Message = NewMessageCode("InvalidThisInInitializer", "Can only use 'this' in an initializer for field initialization (e.g. 'this.x = something') and constructor redirection (e.g. 'this()' or 'this.namedConstructor())", "")

var InvalidUnicodeEscapeUBracket *Message = NewMessageCode("InvalidUnicodeEscapeUBracket", "An escape sequence starting with '\\u{' must be followed by 1 to 6 hexadecimal digits followed by a '}'.", "")

var InvalidUnicodeEscapeUNoBracket *Message = NewMessageCode("InvalidUnicodeEscapeUNoBracket", "An escape sequence starting with '\\u' must be followed by 4 hexadecimal digits.", "")

var InvalidUnicodeEscapeUStarted *Message = NewMessageCode("InvalidUnicodeEscapeUStarted", "An escape sequence starting with '\\u' must be followed by 4 hexadecimal digits or from 1 to 6 digits between '{' and '}'.", "")

var InvalidVoid *Message = NewMessageCode("InvalidVoid", "Type 'void' can't be used here.", "Try removing 'void' keyword or replace it with 'var', 'final', or a type.")

var LatePatternVariableDeclaration *Message = NewMessageCode("LatePatternVariableDeclaration", "A pattern variable declaration may not use the `late` keyword.", "Try removing the keyword `late`.")

var LibraryDirectiveNotFirst *Message = NewMessageCode("LibraryDirectiveNotFirst", "The library directive must appear before all other directives.", "Try moving the library directive before any other directives.")

var LiteralWithClass *Template[func(kind string, lexeme *scanner.Token) *Message]

func withArgumentsLiteralWithClass(kind string, lexeme *scanner.Token) *Message {
	var kind_0 string = ValidateString(kind)
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(LiteralWithClass, "A "+kind_0+" literal can't be prefixed by '"+lexeme_0+"'.", "Try removing '"+lexeme_0+"'", []Arg{{"kind", kind}, {"lexeme", lexeme}})
}

var LiteralWithClassAndNew *Template[func(kind string, lexeme *scanner.Token) *Message]

func withArgumentsLiteralWithClassAndNew(kind string, lexeme *scanner.Token) *Message {
	var kind_0 string = ValidateString(kind)
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(LiteralWithClassAndNew, "A "+kind_0+" literal can't be prefixed by 'new "+lexeme_0+"'.", "Try removing 'new' and '"+lexeme_0+"'", []Arg{{"kind", kind}, {"lexeme", lexeme}})
}

var LiteralWithNew *Message = NewMessageCode("LiteralWithNew", "A literal can't be prefixed by 'new'.", "Try removing 'new'")

var MemberWithSameNameAsClass *Message = NewMessageCode("MemberWithSameNameAsClass", "A class member can't have the same name as the enclosing class.", "Try renaming the member.")

var MetadataSpaceBeforeParenthesis *Message = NewMessageCode("MetadataSpaceBeforeParenthesis", "Annotations can't have spaces or comments before the parenthesis.", "Remove any spaces or comments before the parenthesis.")

var MetadataTypeArguments *Message = NewMessageCode("MetadataTypeArguments", "An annotation can't use type arguments.", "")

var MetadataTypeArgumentsUninstantiated *Message = NewMessageCode("MetadataTypeArgumentsUninstantiated", "An annotation with type arguments must be followed by an argument list.", "")

var MissingAssignableSelector *Message = NewMessageCode("MissingAssignableSelector", "Missing selector such as '.identifier' or '[0]'.", "Try adding a selector.")

var MissingAssignmentInInitializer *Message = NewMessageCode("MissingAssignmentInInitializer", "Expected an assignment after the field name.", "To initialize a field, use the syntax 'name = value'.")

var MissingConstFinalVarOrType *Message = NewMessageCode("MissingConstFinalVarOrType", "Variables must be declared using the keywords 'const', 'final', 'var' or a type name.", "Try adding the name of the type of the variable or the keyword 'var'.")

var MissingExponent *Message = NewMessageCode("MissingExponent", "Numbers in exponential notation should always contain an exponent (an integer number with an optional sign).", "Make sure there is an exponent, and remove any whitespace before it.")

var MissingExpressionInThrow *Message = NewMessageCode("MissingExpressionInThrow", "Missing expression after 'throw'.", "Add an expression after 'throw' or use 'rethrow' to throw a caught exception")

var MissingFunctionParameters *Message = NewMessageCode("MissingFunctionParameters", "A function declaration needs an explicit list of parameters.", "Try adding a parameter list to the function declaration.")

var MissingMethodParameters *Message = NewMessageCode("MissingMethodParameters", "A method declaration needs an explicit list of parameters.", "Try adding a parameter list to the method declaration.")

var MissingOperatorKeyword *Message = NewMessageCode("MissingOperatorKeyword", "Operator declarations must be preceded by the keyword 'operator'.", "Try adding the keyword 'operator'.")

var MissingPrefixInDeferredImport *Message = NewMessageCode("MissingPrefixInDeferredImport", "Deferred imports should have a prefix.", "Try adding a prefix to the import by adding an 'as' clause.")

var MissingPrimaryConstructor *Message = NewMessageCode("MissingPrimaryConstructor", "An extension type declaration must have a primary constructor declaration.", "Try adding a primary constructor to the extension type declaration.")

var MissingPrimaryConstructorParameters *Message = NewMessageCode("MissingPrimaryConstructorParameters", "A primary constructor declaration must have formal parameters.", "Try adding formal parameters after the primary constructor name.")

var MissingTypedefParameters *Message = NewMessageCode("MissingTypedefParameters", "A typedef needs an explicit list of parameters.", "Try adding a parameter list to the typedef.")

var MixinApplicationClassAugmentation *Message = NewMessageCode("MixinApplicationClassAugmentation", "A mixin application class can't be augmented.", "")

var MixinAugmentationHasOnClause *Message = NewMessageCode("MixinAugmentationHasOnClause", "Mixin augmentations can't have 'on' clauses.", "Try removing the 'on' clause.")

var MixinDeclaresConstructor *Message = NewMessageCode("MixinDeclaresConstructor", "Mixins can't declare constructors.", "")

var MixinPrimaryConstructor *Message = NewMessageCode("MixinPrimaryConstructor", "Mixins can't have primary constructors.", "Try removing the primary constructor or changing the mixin to a class.")

var MixinWithClause *Message = NewMessageCode("MixinWithClause", "A mixin can't have a with clause.", "")

var ModifierOutOfOrder *Template[func(expectedLaterModifier string, modifier string) *Message]

func withArgumentsModifierOutOfOrder(expectedLaterModifier string, modifier string) *Message {
	var modifier_0 string = ValidateString(modifier)
	var expectedLaterModifier_0 string = ValidateString(expectedLaterModifier)
	return NewMessage(ModifierOutOfOrder, "The modifier '"+modifier_0+"' should be before the modifier '"+expectedLaterModifier_0+"'.", "Try re-ordering the modifiers.", []Arg{{"modifier", modifier}, {"expectedLaterModifier", expectedLaterModifier}})
}

var MultipleClauses *Template[func(clauseKind string, definitionKind string) *Message]

func withArgumentsMultipleClauses(clauseKind string, definitionKind string) *Message {
	var definitionKind_0 string = ValidateString(definitionKind)
	var clauseKind_0 string = ValidateString(clauseKind)
	return NewMessage(MultipleClauses, "Each '"+definitionKind_0+"' definition can have at most one '"+clauseKind_0+"' clause.", "Try combining all of the '"+clauseKind_0+"' clauses into a single clause.", []Arg{{"definitionKind", definitionKind}, {"clauseKind", clauseKind}})
}

var MultipleCombinators *Message = NewMessageCode("MultipleCombinators", "At most one 'show' or 'hide' combinator can be used on an import or export directive.", "Try combining all of the combinators into a single combinator.")

var MultipleExtends *Message = NewMessageCode("MultipleExtends", "Each class definition can have at most one extends clause.", "Try choosing one superclass and define your class to implement (or mix in) the others.")

var MultipleImplements *Message = NewMessageCode("MultipleImplements", "Each class definition can have at most one implements clause.", "Try combining all of the implements clauses into a single clause.")

var MultipleLibraryDirectives *Message = NewMessageCode("MultipleLibraryDirectives", "Only one library directive may be declared in a file.", "Try removing all but one of the library directives.")

var MultipleOnClauses *Message = NewMessageCode("MultipleOnClauses", "Each mixin definition can have at most one on clause.", "Try combining all of the on clauses into a single clause.")

var MultiplePrimaryConstructorBodyDeclarations *Message = NewMessageCode("MultiplePrimaryConstructorBodyDeclarations", "Only one primary constructor body declaration is allowed.", "Try removing all but one of the primary constructor body declarations.")

var MultipleVarianceModifiers *Message = NewMessageCode("MultipleVarianceModifiers", "Each type parameter can have at most one variance modifier.", "Use at most one of the 'in', 'out', or 'inout' modifiers.")

var MultipleWith *Message = NewMessageCode("MultipleWith", "Each class definition can have at most one with clause.", "Try combining all of the with clauses into a single clause.")

var NamedFunctionExpression *Message = NewMessageCode("NamedFunctionExpression", "A function expression can't have a name.", "")

var NativeClauseShouldBeAnnotation *Message = NewMessageCode("NativeClauseShouldBeAnnotation", "Native clause in this form is deprecated.", "Try removing this native clause and adding @native() or @native('native-name') before the declaration.")

var NewConstructorDotName *Message = NewMessageCode("NewConstructorDotName", "Constructors declared with the 'new' keyword can't use '.' before the constructor name.", "Try replacing the '.' with a space.")

var NewConstructorNewName *Message = NewMessageCode("NewConstructorNewName", "Constructors declared with the 'new' keyword can't be named 'new'.", "Try removing the second 'new' or changing it to a different name.")

var NewConstructorQualifiedName *Message = NewMessageCode("NewConstructorQualifiedName", "Constructors declared with the 'new' keyword can't have qualified names.", "Try removing the class name prefix from the qualified name or removing the 'new' keyword.")

var NonAsciiIdentifier *Template[func(character string, codePoint int) *Message]

func withArgumentsNonAsciiIdentifier(character string, codePoint int) *Message {
	var character_0 string = ValidateCharacter(character)
	var codePoint_0 string = CodePointToUnicode(codePoint)
	return NewMessage(NonAsciiIdentifier, "The non-ASCII character '"+character_0+"' ("+codePoint_0+") can't be used in identifiers, only in strings and comments.", "Try using an US-ASCII letter, a digit, '_' (an underscore), or '$' (a dollar sign).", []Arg{{"character", character}, {"codePoint", codePoint}})
}

var NonAsciiWhitespace *Template[func(codePoint int) *Message]

func withArgumentsNonAsciiWhitespace(codePoint int) *Message {
	var codePoint_0 string = CodePointToUnicode(codePoint)
	return NewMessage(NonAsciiWhitespace, "The non-ASCII space character "+codePoint_0+" can only be used in strings and comments.", "", []Arg{{"codePoint", codePoint}})
}

var NonPartOfDirectiveInPart *Message = NewMessageCode("NonPartOfDirectiveInPart", "The part-of directive must be the only directive in a part.", "Try removing the other directives, or moving them to the library for which this is a part.")

var NonRedirectingGenerativeConstructorWithPrimary *Message = NewMessageCode("NonRedirectingGenerativeConstructorWithPrimary", "Classes with primary constructors can't have non-redirecting generative constructors.", "Try making the constructor redirect to the primary constructor, or remove the primary constructor.")

var NullAwareCascadeOutOfOrder *Message = NewMessageCode("NullAwareCascadeOutOfOrder", "The '?..' cascade operator must be first in the cascade sequence.", "Try moving the '?..' operator to be the first cascade operator in the sequence.")

var OnlyTry *Message = NewMessageCode("OnlyTry", "A try block must be followed by an 'on', 'catch', or 'finally' clause.", "Try adding either a catch or finally clause, or remove the try statement.")

var OperatorWithTypeParameters *Message = NewMessageCode("OperatorWithTypeParameters", "Types parameters aren't allowed when defining an operator.", "Try removing the type parameters.")

var OutOfOrderClauses *Template[func(expectedEarlierClause string, expectedLaterClause string) *Message]

func withArgumentsOutOfOrderClauses(expectedEarlierClause string, expectedLaterClause string) *Message {
	var expectedEarlierClause_0 string = ValidateString(expectedEarlierClause)
	var expectedLaterClause_0 string = ValidateString(expectedLaterClause)
	return NewMessage(OutOfOrderClauses, "The '"+expectedEarlierClause_0+"' clause must come before the '"+expectedLaterClause_0+"' clause.", "Try moving the '"+expectedEarlierClause_0+"' clause before the '"+expectedLaterClause_0+"' clause.", []Arg{{"expectedEarlierClause", expectedEarlierClause}, {"expectedLaterClause", expectedLaterClause}})
}

var PartOfTwice *Message = NewMessageCode("PartOfTwice", "Only one part-of directive may be declared in a file.", "Try removing all but one of the part-of directives.")

var PatternAssignmentDeclaresVariable *Template[func(variableName string) *Message]

func withArgumentsPatternAssignmentDeclaresVariable(variableName string) *Message {
	var variableName_0 string = ValidateAndDemangleName(variableName)
	return NewMessage(PatternAssignmentDeclaresVariable, "Variable '"+variableName_0+"' can't be declared in a pattern assignment.", "Try using a preexisting variable or changing the assignment to a pattern variable declaration.", []Arg{{"variableName", variableName}})
}

var PatternVariableDeclarationOutsideFunctionOrMethod *Message = NewMessageCode("PatternVariableDeclarationOutsideFunctionOrMethod", "A pattern variable declaration may not appear outside a function or method.", "Try declaring ordinary variables and assigning from within a function or method.")

var PositionalAfterNamedArgument *Message = NewMessageCode("PositionalAfterNamedArgument", "Place positional arguments before named arguments.", "Try moving the positional argument before the named arguments, or add a name to the argument.")

var PositionalParameterWithEquals *Message = NewMessageCode("PositionalParameterWithEquals", "Positional optional parameters can't use ':' to specify a default value.", "Try replacing ':' with '='.")

var PrefixAfterCombinator *Message = NewMessageCode("PrefixAfterCombinator", "The prefix ('as' clause) should come before any show/hide combinators.", "Try moving the prefix before the combinators.")

var PrimaryConstructorBodyWithModifier *Template[func(modifier string) *Message]

func withArgumentsPrimaryConstructorBodyWithModifier(modifier string) *Message {
	var modifier_0 string = ValidateString(modifier)
	return NewMessage(PrimaryConstructorBodyWithModifier, "A primary constructor body can't have the modifier '"+modifier_0+"'.", "Try removing the modifier.", []Arg{{"modifier", modifier}})
}

var PrimaryConstructorBodyWithoutDeclaration *Message = NewMessageCode("PrimaryConstructorBodyWithoutDeclaration", "A primary constructor body requires a primary constructor declaration.", "Try adding the primary constructor declaration.")

var PrivateNamedNonFieldParameter *Message = NewMessageCode("PrivateNamedNonFieldParameter", "A named parameter that doesn't refer to an instance variable can't start with an underscore ('_').", "")

var PrivateNamedParameter *Message = NewMessageCode("PrivateNamedParameter", "A named parameter can't start with an underscore ('_').", "")

var RecordLiteralOnePositionalFieldNoTrailingComma *Message = NewMessageCode("RecordLiteralOnePositionalFieldNoTrailingComma", "A record literal with exactly one positional field requires a trailing comma.", "Try adding a trailing comma.")

var RecordLiteralZeroFieldsWithTrailingComma *Message = NewMessageCode("RecordLiteralZeroFieldsWithTrailingComma", "A record literal without fields can't have a trailing comma.", "Try removing the trailing comma.")

var RecordTypeOnePositionalFieldNoTrailingComma *Message = NewMessageCode("RecordTypeOnePositionalFieldNoTrailingComma", "A record type with exactly one positional field requires a trailing comma.", "Try adding a trailing comma.")

var RecordTypeZeroFieldsButTrailingComma *Message = NewMessageCode("RecordTypeZeroFieldsButTrailingComma", "A record type without fields can't have a trailing comma.", "Try removing the trailing comma.")

var RedirectGenerativeToNonGenerativeConstructor *Message = NewMessageCode("RedirectGenerativeToNonGenerativeConstructor", "Generative constructors can't redirect to a factory constructor.", "Try redirecting to a different constructor.")

var RedirectingConstructorWithBody *Message = NewMessageCode("RedirectingConstructorWithBody", "Redirecting constructors can't have a body.", "Try removing the body, or not making this a redirecting constructor.")

var RedirectionInNonFactory *Message = NewMessageCode("RedirectionInNonFactory", "Only factory constructor can specify '=' redirection.", "Try making this a factory constructor, or remove the redirection.")

var RequiredParameterWithDefault *Message = NewMessageCode("RequiredParameterWithDefault", "Non-optional parameters can't have a default value.", "Try removing the default value or making the parameter optional.")

var SealedEnum *Message = NewMessageCode("SealedEnum", "Enums can't be declared to be 'sealed'.", "Try removing the keyword 'sealed'.")

var SealedMixin *Message = NewMessageCode("SealedMixin", "A mixin can't be declared 'sealed'.", "Try removing the 'sealed' keyword.")

var SealedMixinClass *Message = NewMessageCode("SealedMixinClass", "A mixin class can't be declared 'sealed'.", "Try removing the 'sealed' keyword.")

var SetOrMapLiteralTooManyTypeArguments *Message = NewMessageCode("SetOrMapLiteralTooManyTypeArguments", "A set or map literal requires exactly one or two type arguments, respectively.", "")

var SetterConstructor *Message = NewMessageCode("SetterConstructor", "Constructors can't be a setter.", "Try removing 'set'.")

var SetterNotSync *Message = NewMessageCode("SetterNotSync", "Setters can't use 'async', 'async*', or 'sync*'.", "")

var StackOverflow *Message = NewMessageCode("StackOverflow", "The file has too many nested expressions or statements.", "Try simplifying the code.")

var StaticConstructor *Message = NewMessageCode("StaticConstructor", "Constructors can't be static.", "Try removing the keyword 'static'.")

var StaticOperator *Message = NewMessageCode("StaticOperator", "Operators can't be static.", "Try removing the keyword 'static'.")

var SuperInitializingDeclaringParameter *Message = NewMessageCode("SuperInitializingDeclaringParameter", "Declaring parameters can't be super parameters.", "Try removing the `super.` prefix or making the parameter non-declaring.")

var SuperNullAware *Message = NewMessageCode("SuperNullAware", "The operator '?.' cannot be used with 'super' because 'super' cannot be null.", "Try replacing '?.' with '.'")

var SwitchHasCaseAfterDefault *Message = NewMessageCode("SwitchHasCaseAfterDefault", "The default case should be the last case in a switch statement.", "Try moving the default case after the other case clauses.")

var SwitchHasMultipleDefaults *Message = NewMessageCode("SwitchHasMultipleDefaults", "The 'default' case can only be declared once.", "Try removing all but one default case.")

var TopLevelOperator *Message = NewMessageCode("TopLevelOperator", "Operators must be declared within a class.", "Try removing the operator, moving it to a class, or converting it to be a function.")

var TypeAfterVar *Message = NewMessageCode("TypeAfterVar", "Variables can't be declared using both 'var' and a type name.", "Try removing 'var.'")

var TypeArgumentsOnTypeVariable *Template[func(typeVariableName string) *Message]

func withArgumentsTypeArgumentsOnTypeVariable(typeVariableName string) *Message {
	var typeVariableName_0 string = ValidateAndDemangleName(typeVariableName)
	return NewMessage(TypeArgumentsOnTypeVariable, "Can't use type arguments with type variable '"+typeVariableName_0+"'.", "Try removing the type arguments.", []Arg{{"typeVariableName", typeVariableName}})
}

var TypeBeforeFactory *Message = NewMessageCode("TypeBeforeFactory", "Factory constructors cannot have a return type.", "Try removing the type appearing before 'factory'.")

var TypedefAugmentation *Message = NewMessageCode("TypedefAugmentation", "Type aliases can't be augmented.", "")

var TypedefInClass *Message = NewMessageCode("TypedefInClass", "Typedefs can't be declared inside classes.", "Try moving the typedef to the top-level.")

var UnexpectedDollarInString *Message = NewMessageCode("UnexpectedDollarInString", "A '$' has special meaning inside a string, and must be followed by an identifier or an expression in curly braces ({}).", "Try adding a backslash (\\) to escape the '$'.")

var UnexpectedSeparatorInNumber *Message = NewMessageCode("UnexpectedSeparatorInNumber", "Digit separators ('_') in a number literal can only be placed between two digits.", "Try removing the '_'.")

var UnexpectedToken *Template[func(lexeme *scanner.Token) *Message]

func withArgumentsUnexpectedToken(lexeme *scanner.Token) *Message {
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(UnexpectedToken, "Unexpected token '"+lexeme_0+"'.", "", []Arg{{"lexeme", lexeme}})
}

var UnexpectedTokens *Message = NewMessageCode("UnexpectedTokens", "Unexpected tokens.", "")

var UnmatchedToken *Template[func(expected string, lexeme *scanner.Token) *Message]

func withArgumentsUnmatchedToken(expected string, lexeme *scanner.Token) *Message {
	var expected_0 string = ValidateString(expected)
	var lexeme_0 string = TokenToLexeme(lexeme)
	return NewMessage(UnmatchedToken, "Can't find '"+expected_0+"' to match '"+lexeme_0+"'.", "", []Arg{{"expected", expected}, {"lexeme", lexeme}})
}

var Unspecified *Template[func(message string) *Message]

func withArgumentsUnspecified(message string) *Message {
	var message_0 string = ValidateString(message)
	return NewMessage(Unspecified, message_0, "", []Arg{{"message", message}})
}

var UnsupportedOperator *Template[func(operator *scanner.Token) *Message]

func withArgumentsUnsupportedOperator(operator *scanner.Token) *Message {
	var operator_0 string = TokenToLexeme(operator)
	return NewMessage(UnsupportedOperator, "The '"+operator_0+"' operator is not supported.", "", []Arg{{"operator", operator}})
}

var UnsupportedPrefixPlus *Message = NewMessageCode("UnsupportedPrefixPlus", "'+' is not a prefix operator.", "Try removing '+'.")

var UnterminatedComment *Message = NewMessageCode("UnterminatedComment", "Comment starting with '/*' must end with '*/'.", "")

var UnterminatedString *Template[func(expectedCloseQuote string, openQuote string) *Message]

func withArgumentsUnterminatedString(expectedCloseQuote string, openQuote string) *Message {
	var openQuote_0 string = ValidateString(openQuote)
	var expectedCloseQuote_0 string = ValidateString(expectedCloseQuote)
	return NewMessage(UnterminatedString, "String starting with "+openQuote_0+" must end with "+expectedCloseQuote_0+".", "", []Arg{{"openQuote", openQuote}, {"expectedCloseQuote", expectedCloseQuote}})
}

var VarAsTypeName *Message = NewMessageCode("VarAsTypeName", "The keyword 'var' can't be used as a type name.", "")

var VarReturnType *Message = NewMessageCode("VarReturnType", "The return type can't be 'var'.", "Try removing the keyword 'var', or replacing it with the name of the return type.")

var VariablePatternKeywordInDeclarationContext *Message = NewMessageCode("VariablePatternKeywordInDeclarationContext", "Variable patterns in declaration context can't specify 'var' or 'final' keyword.", "Try removing the keyword.")

var VoidWithTypeArguments *Message = NewMessageCode("VoidWithTypeArguments", "Type 'void' can't have type arguments.", "Try removing the type arguments.")

var WithBeforeExtends *Message = NewMessageCode("WithBeforeExtends", "The extends clause must be before the with clause.", "Try moving the extends clause before the with clause.")

var YieldAsIdentifier *Message = NewMessageCode("YieldAsIdentifier", "'yield' can't be used as an identifier in 'async', 'async*', or 'sync*' methods.", "")

var YieldNotGenerator *Message = NewMessageCode("YieldNotGenerator", "'yield' can only be used in 'sync*' or 'async*' methods.", "")

type PseudoSharedCode int

const (
	PseudoSharedCodeAbstractExtensionField PseudoSharedCode = iota
	PseudoSharedCodeAssertAsExpression
	PseudoSharedCodeAsyncForInWrongContext
	PseudoSharedCodeAsyncKeywordUsedAsIdentifier
	PseudoSharedCodeAwaitInWrongContext
	PseudoSharedCodeBuiltInIdentifierAsType
	PseudoSharedCodeBuiltInIdentifierInDeclaration
	PseudoSharedCodeConstConstructorWithBody
	PseudoSharedCodeConstNotInitialized
	PseudoSharedCodeDefaultValueInFunctionType
	PseudoSharedCodeEncoding
	PseudoSharedCodeExpectedClassMember
	PseudoSharedCodeExpectedExecutable
	PseudoSharedCodeExpectedStringLiteral
	PseudoSharedCodeExpectedToken
	PseudoSharedCodeExpectedTypeName
	PseudoSharedCodeExtensionDeclaresInstanceField
	PseudoSharedCodeExtensionTypeDeclaresInstanceField
	PseudoSharedCodeFastaCliArgumentRequired
	PseudoSharedCodeFinalNotInitialized
	PseudoSharedCodeGetterWithParameters
	PseudoSharedCodeIllegalCharacter
	PseudoSharedCodeInternalProblemStackNotEmpty
	PseudoSharedCodeInternalProblemUnhandled
	PseudoSharedCodeInternalProblemUnsupported
	PseudoSharedCodeInvalidCodePoint
	PseudoSharedCodeInvalidInlineFunctionType
	PseudoSharedCodeInvalidLiteralInConfiguration
	PseudoSharedCodeInvalidModifierOnSetter
	PseudoSharedCodeMissingDigit
	PseudoSharedCodeMissingEnumBody
	PseudoSharedCodeMissingFunctionBody
	PseudoSharedCodeMissingFunctionParameters
	PseudoSharedCodeMissingHexDigit
	PseudoSharedCodeMissingIdentifier
	PseudoSharedCodeMissingMethodParameters
	PseudoSharedCodeMissingStarAfterSync
	PseudoSharedCodeMissingTypedefParameters
	PseudoSharedCodeMultipleImplementsClauses
	PseudoSharedCodeNamedFunctionExpression
	PseudoSharedCodeNamedParameterOutsideGroup
	PseudoSharedCodeNonPartOfDirectiveInPart
	PseudoSharedCodeNonSyncAbstractMethod
	PseudoSharedCodeNonSyncFactory
	PseudoSharedCodePositionalAfterNamedArgument
	PseudoSharedCodePrivateNamedNonFieldParameter
	PseudoSharedCodePrivateOptionalParameter
	PseudoSharedCodeReturnInGenerator
	PseudoSharedCodeSetOrMapLiteralTooManyTypeArguments
	PseudoSharedCodeUnexpectedDollarInString
	PseudoSharedCodeUnexpectedSeparatorInNumber
	PseudoSharedCodeUnexpectedToken
	PseudoSharedCodeUnspecified
	PseudoSharedCodeUnsupportedOperator
	PseudoSharedCodeUnterminatedMultiLineComment
	PseudoSharedCodeUnterminatedStringLiteral
	PseudoSharedCodeWrongSeparatorForPositionalParameter
	PseudoSharedCodeYieldInNonGenerator
)

var pseudoSharedCodeNames = [...]string{"abstractExtensionField", "assertAsExpression", "asyncForInWrongContext", "asyncKeywordUsedAsIdentifier", "awaitInWrongContext", "builtInIdentifierAsType", "builtInIdentifierInDeclaration", "constConstructorWithBody", "constNotInitialized", "defaultValueInFunctionType", "encoding", "expectedClassMember", "expectedExecutable", "expectedStringLiteral", "expectedToken", "expectedTypeName", "extensionDeclaresInstanceField", "extensionTypeDeclaresInstanceField", "fastaCliArgumentRequired", "finalNotInitialized", "getterWithParameters", "illegalCharacter", "internalProblemStackNotEmpty", "internalProblemUnhandled", "internalProblemUnsupported", "invalidCodePoint", "invalidInlineFunctionType", "invalidLiteralInConfiguration", "invalidModifierOnSetter", "missingDigit", "missingEnumBody", "missingFunctionBody", "missingFunctionParameters", "missingHexDigit", "missingIdentifier", "missingMethodParameters", "missingStarAfterSync", "missingTypedefParameters", "multipleImplementsClauses", "namedFunctionExpression", "namedParameterOutsideGroup", "nonPartOfDirectiveInPart", "nonSyncAbstractMethod", "nonSyncFactory", "positionalAfterNamedArgument", "privateNamedNonFieldParameter", "privateOptionalParameter", "returnInGenerator", "setOrMapLiteralTooManyTypeArguments", "unexpectedDollarInString", "unexpectedSeparatorInNumber", "unexpectedToken", "unspecified", "unsupportedOperator", "unterminatedMultiLineComment", "unterminatedStringLiteral", "wrongSeparatorForPositionalParameter", "yieldInNonGenerator"}

var PseudoSharedCodeValues = []PseudoSharedCode{PseudoSharedCodeAbstractExtensionField, PseudoSharedCodeAssertAsExpression, PseudoSharedCodeAsyncForInWrongContext, PseudoSharedCodeAsyncKeywordUsedAsIdentifier, PseudoSharedCodeAwaitInWrongContext, PseudoSharedCodeBuiltInIdentifierAsType, PseudoSharedCodeBuiltInIdentifierInDeclaration, PseudoSharedCodeConstConstructorWithBody, PseudoSharedCodeConstNotInitialized, PseudoSharedCodeDefaultValueInFunctionType, PseudoSharedCodeEncoding, PseudoSharedCodeExpectedClassMember, PseudoSharedCodeExpectedExecutable, PseudoSharedCodeExpectedStringLiteral, PseudoSharedCodeExpectedToken, PseudoSharedCodeExpectedTypeName, PseudoSharedCodeExtensionDeclaresInstanceField, PseudoSharedCodeExtensionTypeDeclaresInstanceField, PseudoSharedCodeFastaCliArgumentRequired, PseudoSharedCodeFinalNotInitialized, PseudoSharedCodeGetterWithParameters, PseudoSharedCodeIllegalCharacter, PseudoSharedCodeInternalProblemStackNotEmpty, PseudoSharedCodeInternalProblemUnhandled, PseudoSharedCodeInternalProblemUnsupported, PseudoSharedCodeInvalidCodePoint, PseudoSharedCodeInvalidInlineFunctionType, PseudoSharedCodeInvalidLiteralInConfiguration, PseudoSharedCodeInvalidModifierOnSetter, PseudoSharedCodeMissingDigit, PseudoSharedCodeMissingEnumBody, PseudoSharedCodeMissingFunctionBody, PseudoSharedCodeMissingFunctionParameters, PseudoSharedCodeMissingHexDigit, PseudoSharedCodeMissingIdentifier, PseudoSharedCodeMissingMethodParameters, PseudoSharedCodeMissingStarAfterSync, PseudoSharedCodeMissingTypedefParameters, PseudoSharedCodeMultipleImplementsClauses, PseudoSharedCodeNamedFunctionExpression, PseudoSharedCodeNamedParameterOutsideGroup, PseudoSharedCodeNonPartOfDirectiveInPart, PseudoSharedCodeNonSyncAbstractMethod, PseudoSharedCodeNonSyncFactory, PseudoSharedCodePositionalAfterNamedArgument, PseudoSharedCodePrivateNamedNonFieldParameter, PseudoSharedCodePrivateOptionalParameter, PseudoSharedCodeReturnInGenerator, PseudoSharedCodeSetOrMapLiteralTooManyTypeArguments, PseudoSharedCodeUnexpectedDollarInString, PseudoSharedCodeUnexpectedSeparatorInNumber, PseudoSharedCodeUnexpectedToken, PseudoSharedCodeUnspecified, PseudoSharedCodeUnsupportedOperator, PseudoSharedCodeUnterminatedMultiLineComment, PseudoSharedCodeUnterminatedStringLiteral, PseudoSharedCodeWrongSeparatorForPositionalParameter, PseudoSharedCodeYieldInNonGenerator}

func (this PseudoSharedCode) Name() string { return pseudoSharedCodeNames[this] }

func (this PseudoSharedCode) Index() int { return int(this) }

func (this PseudoSharedCode) String() string {
	return "PseudoSharedCode." + pseudoSharedCodeNames[this]
}

type SharedCode int

const (
	SharedCodeAbstractClassMember SharedCode = iota
	SharedCodeAbstractExternalField
	SharedCodeAbstractFinalBaseClass
	SharedCodeAbstractFinalInterfaceClass
	SharedCodeAbstractLateField
	SharedCodeAbstractSealedClass
	SharedCodeAbstractStaticField
	SharedCodeAnnotationOnTypeArgument
	SharedCodeAnnotationSpaceBeforeParenthesis
	SharedCodeAnnotationWithTypeArguments
	SharedCodeAnnotationWithTypeArgumentsUninstantiated
	SharedCodeAnonymousMethodWrongParameterList
	SharedCodeAssignmentToPrimaryConstructorParameter
	SharedCodeAugmentationExtendsClauseAlreadyPresent
	SharedCodeBaseEnum
	SharedCodeBinaryOperatorWrittenOut
	SharedCodeBreakOutsideOfLoop
	SharedCodeCatchSyntax
	SharedCodeCatchSyntaxExtraParameters
	SharedCodeClassInClass
	SharedCodeColonInPlaceOfIn
	SharedCodeConflictingModifiers
	SharedCodeConstAndFinal
	SharedCodeConstClass
	SharedCodeConstFactory
	SharedCodeConstMethod
	SharedCodeConstWithoutPrimaryConstructor
	SharedCodeConstructorWithReturnType
	SharedCodeConstructorWithTypeArguments
	SharedCodeContinueOutsideOfLoop
	SharedCodeContinueWithoutLabelInCase
	SharedCodeCovariantAndStatic
	SharedCodeCovariantMember
	SharedCodeDefaultInSwitchExpression
	SharedCodeDeferredAfterPrefix
	SharedCodeDirectiveAfterDeclaration
	SharedCodeDuplicateDeferred
	SharedCodeDuplicateLabelInSwitchStatement
	SharedCodeDuplicatePrefix
	SharedCodeDuplicatedModifier
	SharedCodeEmptyRecordLiteralWithComma
	SharedCodeEmptyRecordTypeNamedFieldsList
	SharedCodeEmptyRecordTypeWithComma
	SharedCodeEnumInClass
	SharedCodeEqualityCannotBeEqualityOperand
	SharedCodeExpectedCatchClauseBody
	SharedCodeExpectedClassBody
	SharedCodeExpectedElseOrComma
	SharedCodeExpectedExtensionBody
	SharedCodeExpectedExtensionTypeBody
	SharedCodeExpectedFinallyClauseBody
	SharedCodeExpectedIdentifierButGotKeyword
	SharedCodeExpectedInstead
	SharedCodeExpectedMixinBody
	SharedCodeExpectedSwitchExpressionBody
	SharedCodeExpectedSwitchStatementBody
	SharedCodeExpectedTryStatementBody
	SharedCodeExperimentNotEnabled
	SharedCodeExperimentNotEnabledOffByDefault
	SharedCodeExportDirectiveAfterPartDirective
	SharedCodeExtensionAugmentationHasOnClause
	SharedCodeExtensionAugmentationWithoutName
	SharedCodeExtensionDeclaresAbstractMember
	SharedCodeExtensionDeclaresConstructor
	SharedCodeExtensionPrimaryConstructor
	SharedCodeExtensionTypeAugmentationSpecifiesRepresentationField
	SharedCodeExtensionTypeExtends
	SharedCodeExtensionTypeWith
	SharedCodeExtensionTypeWithAbstractMember
	SharedCodeExternalClass
	SharedCodeExternalConstructorWithFieldInitializers
	SharedCodeExternalConstructorWithInitializer
	SharedCodeExternalEnum
	SharedCodeExternalFactoryRedirection
	SharedCodeExternalFactoryWithBody
	SharedCodeExternalLateField
	SharedCodeExternalMethodWithBody
	SharedCodeExternalTypedef
	SharedCodeExtraneousModifier
	SharedCodeExtraneousModifierInExtensionType
	SharedCodeExtraneousModifierInPrimaryConstructor
	SharedCodeFactoryConstructorNewName
	SharedCodeFactoryTopLevelDeclaration
	SharedCodeFieldInitializedInDeclarationAndInitializerOfPrimaryConstructor
	SharedCodeFieldInitializedInDeclarationAndParameterOfPrimaryConstructor
	SharedCodeFieldInitializedOutsideDeclaringClass
	SharedCodeFieldInitializerOutsideConstructor
	SharedCodeFinalAndCovariant
	SharedCodeFinalAndCovariantLateWithInitializer
	SharedCodeFinalAndVar
	SharedCodeFinalEnum
	SharedCodeFinalMixin
	SharedCodeFinalMixinClass
	SharedCodeFunctionTypedParameterVar
	SharedCodeGetterConstructor
	SharedCodeIllegalAssignmentToNonAssignable
	SharedCodeIllegalPatternAssignmentVariableName
	SharedCodeIllegalPatternIdentifierName
	SharedCodeIllegalPatternVariableName
	SharedCodeImplementsBeforeExtends
	SharedCodeImplementsBeforeOn
	SharedCodeImplementsBeforeWith
	SharedCodeImportDirectiveAfterPartDirective
	SharedCodeInitializedVariableInForEach
	SharedCodeInitializingDeclaringParameter
	SharedCodeInterfaceEnum
	SharedCodeInterfaceMixin
	SharedCodeInterfaceMixinClass
	SharedCodeInvalidAwaitInFor
	SharedCodeInvalidConstantConstPrefix
	SharedCodeInvalidConstantPatternBinary
	SharedCodeInvalidConstantPatternDuplicateConst
	SharedCodeInvalidConstantPatternEmptyRecordLiteral
	SharedCodeInvalidConstantPatternGeneric
	SharedCodeInvalidConstantPatternNegation
	SharedCodeInvalidConstantPatternUnary
	SharedCodeInvalidConstructorName
	SharedCodeInvalidCovariantModifierInPrimaryConstructor
	SharedCodeInvalidHexEscape
	SharedCodeInvalidInitializer
	SharedCodeInvalidInsideUnaryPattern
	SharedCodeInvalidOperator
	SharedCodeInvalidOperatorQuestionmarkPeriodForSuper
	SharedCodeInvalidSuperInInitializer
	SharedCodeInvalidThisInInitializer
	SharedCodeInvalidUnicodeEscapeStarted
	SharedCodeInvalidUnicodeEscapeUBracket
	SharedCodeInvalidUnicodeEscapeUNoBracket
	SharedCodeInvalidUnicodeEscapeUStarted
	SharedCodeInvalidUseOfCovariantInExtension
	SharedCodeLatePatternVariableDeclaration
	SharedCodeLibraryDirectiveNotFirst
	SharedCodeLiteralWithClass
	SharedCodeLiteralWithClassAndNew
	SharedCodeLiteralWithNew
	SharedCodeMemberWithClassName
	SharedCodeMissingAssignableSelector
	SharedCodeMissingAssignmentInInitializer
	SharedCodeMissingCatchOrFinally
	SharedCodeMissingConstFinalVarOrType
	SharedCodeMissingExpressionInThrow
	SharedCodeMissingInitializer
	SharedCodeMissingKeywordOperator
	SharedCodeMissingPrefixInDeferredImport
	SharedCodeMissingPrimaryConstructor
	SharedCodeMissingPrimaryConstructorParameters
	SharedCodeMissingStatement
	SharedCodeMixinApplicationClassAugmentation
	SharedCodeMixinAugmentationHasOnClause
	SharedCodeMixinDeclaresConstructor
	SharedCodeMixinPrimaryConstructor
	SharedCodeMixinWithClause
	SharedCodeModifierOutOfOrder
	SharedCodeMultipleClauses
	SharedCodeMultipleCombinators
	SharedCodeMultipleExtendsClauses
	SharedCodeMultipleLibraryDirectives
	SharedCodeMultipleOnClauses
	SharedCodeMultiplePartOfDirectives
	SharedCodeMultiplePrimaryConstructorBodyDeclarations
	SharedCodeMultipleVarianceModifiers
	SharedCodeMultipleWithClauses
	SharedCodeNativeClauseShouldBeAnnotation
	SharedCodeNewConstructorDotName
	SharedCodeNewConstructorNewName
	SharedCodeNewConstructorQualifiedName
	SharedCodeNonRedirectingGenerativeConstructorWithPrimary
	SharedCodeNullAwareCascadeOutOfOrder
	SharedCodeOutOfOrderClauses
	SharedCodePatternAssignmentDeclaresVariable
	SharedCodePatternVariableDeclarationOutsideFunctionOrMethod
	SharedCodePrefixAfterCombinator
	SharedCodePrimaryConstructorBodyWithModifier
	SharedCodePrimaryConstructorBodyWithoutDeclaration
	SharedCodeRecordLiteralOnePositionalNoTrailingComma
	SharedCodeRecordTypeOnePositionalNoTrailingComma
	SharedCodeRedirectGenerativeToNonGenerativeConstructor
	SharedCodeRedirectingConstructorWithBody
	SharedCodeRedirectionInNonFactoryConstructor
	SharedCodeSealedEnum
	SharedCodeSealedMixin
	SharedCodeSealedMixinClass
	SharedCodeSetterConstructor
	SharedCodeStackOverflow
	SharedCodeStaticConstructor
	SharedCodeStaticOperator
	SharedCodeSuperInitializingDeclaringParameter
	SharedCodeSwitchHasCaseAfterDefaultCase
	SharedCodeSwitchHasMultipleDefaultCases
	SharedCodeTopLevelOperator
	SharedCodeTypeArgumentsOnTypeVariable
	SharedCodeTypeBeforeFactory
	SharedCodeTypeParameterOnConstructor
	SharedCodeTypeParameterOnOperator
	SharedCodeTypedefAugmentation
	SharedCodeTypedefInClass
	SharedCodeUnexpectedTokens
	SharedCodeVarAndType
	SharedCodeVarAsTypeName
	SharedCodeVarReturnType
	SharedCodeVariablePatternKeywordInDeclarationContext
	SharedCodeVoidWithTypeArguments
	SharedCodeWithBeforeExtends
)

var sharedCodeNames = [...]string{"abstractClassMember", "abstractExternalField", "abstractFinalBaseClass", "abstractFinalInterfaceClass", "abstractLateField", "abstractSealedClass", "abstractStaticField", "annotationOnTypeArgument", "annotationSpaceBeforeParenthesis", "annotationWithTypeArguments", "annotationWithTypeArgumentsUninstantiated", "anonymousMethodWrongParameterList", "assignmentToPrimaryConstructorParameter", "augmentationExtendsClauseAlreadyPresent", "baseEnum", "binaryOperatorWrittenOut", "breakOutsideOfLoop", "catchSyntax", "catchSyntaxExtraParameters", "classInClass", "colonInPlaceOfIn", "conflictingModifiers", "constAndFinal", "constClass", "constFactory", "constMethod", "constWithoutPrimaryConstructor", "constructorWithReturnType", "constructorWithTypeArguments", "continueOutsideOfLoop", "continueWithoutLabelInCase", "covariantAndStatic", "covariantMember", "defaultInSwitchExpression", "deferredAfterPrefix", "directiveAfterDeclaration", "duplicateDeferred", "duplicateLabelInSwitchStatement", "duplicatePrefix", "duplicatedModifier", "emptyRecordLiteralWithComma", "emptyRecordTypeNamedFieldsList", "emptyRecordTypeWithComma", "enumInClass", "equalityCannotBeEqualityOperand", "expectedCatchClauseBody", "expectedClassBody", "expectedElseOrComma", "expectedExtensionBody", "expectedExtensionTypeBody", "expectedFinallyClauseBody", "expectedIdentifierButGotKeyword", "expectedInstead", "expectedMixinBody", "expectedSwitchExpressionBody", "expectedSwitchStatementBody", "expectedTryStatementBody", "experimentNotEnabled", "experimentNotEnabledOffByDefault", "exportDirectiveAfterPartDirective", "extensionAugmentationHasOnClause", "extensionAugmentationWithoutName", "extensionDeclaresAbstractMember", "extensionDeclaresConstructor", "extensionPrimaryConstructor", "extensionTypeAugmentationSpecifiesRepresentationField", "extensionTypeExtends", "extensionTypeWith", "extensionTypeWithAbstractMember", "externalClass", "externalConstructorWithFieldInitializers", "externalConstructorWithInitializer", "externalEnum", "externalFactoryRedirection", "externalFactoryWithBody", "externalLateField", "externalMethodWithBody", "externalTypedef", "extraneousModifier", "extraneousModifierInExtensionType", "extraneousModifierInPrimaryConstructor", "factoryConstructorNewName", "factoryTopLevelDeclaration", "fieldInitializedInDeclarationAndInitializerOfPrimaryConstructor", "fieldInitializedInDeclarationAndParameterOfPrimaryConstructor", "fieldInitializedOutsideDeclaringClass", "fieldInitializerOutsideConstructor", "finalAndCovariant", "finalAndCovariantLateWithInitializer", "finalAndVar", "finalEnum", "finalMixin", "finalMixinClass", "functionTypedParameterVar", "getterConstructor", "illegalAssignmentToNonAssignable", "illegalPatternAssignmentVariableName", "illegalPatternIdentifierName", "illegalPatternVariableName", "implementsBeforeExtends", "implementsBeforeOn", "implementsBeforeWith", "importDirectiveAfterPartDirective", "initializedVariableInForEach", "initializingDeclaringParameter", "interfaceEnum", "interfaceMixin", "interfaceMixinClass", "invalidAwaitInFor", "invalidConstantConstPrefix", "invalidConstantPatternBinary", "invalidConstantPatternDuplicateConst", "invalidConstantPatternEmptyRecordLiteral", "invalidConstantPatternGeneric", "invalidConstantPatternNegation", "invalidConstantPatternUnary", "invalidConstructorName", "invalidCovariantModifierInPrimaryConstructor", "invalidHexEscape", "invalidInitializer", "invalidInsideUnaryPattern", "invalidOperator", "invalidOperatorQuestionmarkPeriodForSuper", "invalidSuperInInitializer", "invalidThisInInitializer", "invalidUnicodeEscapeStarted", "invalidUnicodeEscapeUBracket", "invalidUnicodeEscapeUNoBracket", "invalidUnicodeEscapeUStarted", "invalidUseOfCovariantInExtension", "latePatternVariableDeclaration", "libraryDirectiveNotFirst", "literalWithClass", "literalWithClassAndNew", "literalWithNew", "memberWithClassName", "missingAssignableSelector", "missingAssignmentInInitializer", "missingCatchOrFinally", "missingConstFinalVarOrType", "missingExpressionInThrow", "missingInitializer", "missingKeywordOperator", "missingPrefixInDeferredImport", "missingPrimaryConstructor", "missingPrimaryConstructorParameters", "missingStatement", "mixinApplicationClassAugmentation", "mixinAugmentationHasOnClause", "mixinDeclaresConstructor", "mixinPrimaryConstructor", "mixinWithClause", "modifierOutOfOrder", "multipleClauses", "multipleCombinators", "multipleExtendsClauses", "multipleLibraryDirectives", "multipleOnClauses", "multiplePartOfDirectives", "multiplePrimaryConstructorBodyDeclarations", "multipleVarianceModifiers", "multipleWithClauses", "nativeClauseShouldBeAnnotation", "newConstructorDotName", "newConstructorNewName", "newConstructorQualifiedName", "nonRedirectingGenerativeConstructorWithPrimary", "nullAwareCascadeOutOfOrder", "outOfOrderClauses", "patternAssignmentDeclaresVariable", "patternVariableDeclarationOutsideFunctionOrMethod", "prefixAfterCombinator", "primaryConstructorBodyWithModifier", "primaryConstructorBodyWithoutDeclaration", "recordLiteralOnePositionalNoTrailingComma", "recordTypeOnePositionalNoTrailingComma", "redirectGenerativeToNonGenerativeConstructor", "redirectingConstructorWithBody", "redirectionInNonFactoryConstructor", "sealedEnum", "sealedMixin", "sealedMixinClass", "setterConstructor", "stackOverflow", "staticConstructor", "staticOperator", "superInitializingDeclaringParameter", "switchHasCaseAfterDefaultCase", "switchHasMultipleDefaultCases", "topLevelOperator", "typeArgumentsOnTypeVariable", "typeBeforeFactory", "typeParameterOnConstructor", "typeParameterOnOperator", "typedefAugmentation", "typedefInClass", "unexpectedTokens", "varAndType", "varAsTypeName", "varReturnType", "variablePatternKeywordInDeclarationContext", "voidWithTypeArguments", "withBeforeExtends"}

var SharedCodeValues = []SharedCode{SharedCodeAbstractClassMember, SharedCodeAbstractExternalField, SharedCodeAbstractFinalBaseClass, SharedCodeAbstractFinalInterfaceClass, SharedCodeAbstractLateField, SharedCodeAbstractSealedClass, SharedCodeAbstractStaticField, SharedCodeAnnotationOnTypeArgument, SharedCodeAnnotationSpaceBeforeParenthesis, SharedCodeAnnotationWithTypeArguments, SharedCodeAnnotationWithTypeArgumentsUninstantiated, SharedCodeAnonymousMethodWrongParameterList, SharedCodeAssignmentToPrimaryConstructorParameter, SharedCodeAugmentationExtendsClauseAlreadyPresent, SharedCodeBaseEnum, SharedCodeBinaryOperatorWrittenOut, SharedCodeBreakOutsideOfLoop, SharedCodeCatchSyntax, SharedCodeCatchSyntaxExtraParameters, SharedCodeClassInClass, SharedCodeColonInPlaceOfIn, SharedCodeConflictingModifiers, SharedCodeConstAndFinal, SharedCodeConstClass, SharedCodeConstFactory, SharedCodeConstMethod, SharedCodeConstWithoutPrimaryConstructor, SharedCodeConstructorWithReturnType, SharedCodeConstructorWithTypeArguments, SharedCodeContinueOutsideOfLoop, SharedCodeContinueWithoutLabelInCase, SharedCodeCovariantAndStatic, SharedCodeCovariantMember, SharedCodeDefaultInSwitchExpression, SharedCodeDeferredAfterPrefix, SharedCodeDirectiveAfterDeclaration, SharedCodeDuplicateDeferred, SharedCodeDuplicateLabelInSwitchStatement, SharedCodeDuplicatePrefix, SharedCodeDuplicatedModifier, SharedCodeEmptyRecordLiteralWithComma, SharedCodeEmptyRecordTypeNamedFieldsList, SharedCodeEmptyRecordTypeWithComma, SharedCodeEnumInClass, SharedCodeEqualityCannotBeEqualityOperand, SharedCodeExpectedCatchClauseBody, SharedCodeExpectedClassBody, SharedCodeExpectedElseOrComma, SharedCodeExpectedExtensionBody, SharedCodeExpectedExtensionTypeBody, SharedCodeExpectedFinallyClauseBody, SharedCodeExpectedIdentifierButGotKeyword, SharedCodeExpectedInstead, SharedCodeExpectedMixinBody, SharedCodeExpectedSwitchExpressionBody, SharedCodeExpectedSwitchStatementBody, SharedCodeExpectedTryStatementBody, SharedCodeExperimentNotEnabled, SharedCodeExperimentNotEnabledOffByDefault, SharedCodeExportDirectiveAfterPartDirective, SharedCodeExtensionAugmentationHasOnClause, SharedCodeExtensionAugmentationWithoutName, SharedCodeExtensionDeclaresAbstractMember, SharedCodeExtensionDeclaresConstructor, SharedCodeExtensionPrimaryConstructor, SharedCodeExtensionTypeAugmentationSpecifiesRepresentationField, SharedCodeExtensionTypeExtends, SharedCodeExtensionTypeWith, SharedCodeExtensionTypeWithAbstractMember, SharedCodeExternalClass, SharedCodeExternalConstructorWithFieldInitializers, SharedCodeExternalConstructorWithInitializer, SharedCodeExternalEnum, SharedCodeExternalFactoryRedirection, SharedCodeExternalFactoryWithBody, SharedCodeExternalLateField, SharedCodeExternalMethodWithBody, SharedCodeExternalTypedef, SharedCodeExtraneousModifier, SharedCodeExtraneousModifierInExtensionType, SharedCodeExtraneousModifierInPrimaryConstructor, SharedCodeFactoryConstructorNewName, SharedCodeFactoryTopLevelDeclaration, SharedCodeFieldInitializedInDeclarationAndInitializerOfPrimaryConstructor, SharedCodeFieldInitializedInDeclarationAndParameterOfPrimaryConstructor, SharedCodeFieldInitializedOutsideDeclaringClass, SharedCodeFieldInitializerOutsideConstructor, SharedCodeFinalAndCovariant, SharedCodeFinalAndCovariantLateWithInitializer, SharedCodeFinalAndVar, SharedCodeFinalEnum, SharedCodeFinalMixin, SharedCodeFinalMixinClass, SharedCodeFunctionTypedParameterVar, SharedCodeGetterConstructor, SharedCodeIllegalAssignmentToNonAssignable, SharedCodeIllegalPatternAssignmentVariableName, SharedCodeIllegalPatternIdentifierName, SharedCodeIllegalPatternVariableName, SharedCodeImplementsBeforeExtends, SharedCodeImplementsBeforeOn, SharedCodeImplementsBeforeWith, SharedCodeImportDirectiveAfterPartDirective, SharedCodeInitializedVariableInForEach, SharedCodeInitializingDeclaringParameter, SharedCodeInterfaceEnum, SharedCodeInterfaceMixin, SharedCodeInterfaceMixinClass, SharedCodeInvalidAwaitInFor, SharedCodeInvalidConstantConstPrefix, SharedCodeInvalidConstantPatternBinary, SharedCodeInvalidConstantPatternDuplicateConst, SharedCodeInvalidConstantPatternEmptyRecordLiteral, SharedCodeInvalidConstantPatternGeneric, SharedCodeInvalidConstantPatternNegation, SharedCodeInvalidConstantPatternUnary, SharedCodeInvalidConstructorName, SharedCodeInvalidCovariantModifierInPrimaryConstructor, SharedCodeInvalidHexEscape, SharedCodeInvalidInitializer, SharedCodeInvalidInsideUnaryPattern, SharedCodeInvalidOperator, SharedCodeInvalidOperatorQuestionmarkPeriodForSuper, SharedCodeInvalidSuperInInitializer, SharedCodeInvalidThisInInitializer, SharedCodeInvalidUnicodeEscapeStarted, SharedCodeInvalidUnicodeEscapeUBracket, SharedCodeInvalidUnicodeEscapeUNoBracket, SharedCodeInvalidUnicodeEscapeUStarted, SharedCodeInvalidUseOfCovariantInExtension, SharedCodeLatePatternVariableDeclaration, SharedCodeLibraryDirectiveNotFirst, SharedCodeLiteralWithClass, SharedCodeLiteralWithClassAndNew, SharedCodeLiteralWithNew, SharedCodeMemberWithClassName, SharedCodeMissingAssignableSelector, SharedCodeMissingAssignmentInInitializer, SharedCodeMissingCatchOrFinally, SharedCodeMissingConstFinalVarOrType, SharedCodeMissingExpressionInThrow, SharedCodeMissingInitializer, SharedCodeMissingKeywordOperator, SharedCodeMissingPrefixInDeferredImport, SharedCodeMissingPrimaryConstructor, SharedCodeMissingPrimaryConstructorParameters, SharedCodeMissingStatement, SharedCodeMixinApplicationClassAugmentation, SharedCodeMixinAugmentationHasOnClause, SharedCodeMixinDeclaresConstructor, SharedCodeMixinPrimaryConstructor, SharedCodeMixinWithClause, SharedCodeModifierOutOfOrder, SharedCodeMultipleClauses, SharedCodeMultipleCombinators, SharedCodeMultipleExtendsClauses, SharedCodeMultipleLibraryDirectives, SharedCodeMultipleOnClauses, SharedCodeMultiplePartOfDirectives, SharedCodeMultiplePrimaryConstructorBodyDeclarations, SharedCodeMultipleVarianceModifiers, SharedCodeMultipleWithClauses, SharedCodeNativeClauseShouldBeAnnotation, SharedCodeNewConstructorDotName, SharedCodeNewConstructorNewName, SharedCodeNewConstructorQualifiedName, SharedCodeNonRedirectingGenerativeConstructorWithPrimary, SharedCodeNullAwareCascadeOutOfOrder, SharedCodeOutOfOrderClauses, SharedCodePatternAssignmentDeclaresVariable, SharedCodePatternVariableDeclarationOutsideFunctionOrMethod, SharedCodePrefixAfterCombinator, SharedCodePrimaryConstructorBodyWithModifier, SharedCodePrimaryConstructorBodyWithoutDeclaration, SharedCodeRecordLiteralOnePositionalNoTrailingComma, SharedCodeRecordTypeOnePositionalNoTrailingComma, SharedCodeRedirectGenerativeToNonGenerativeConstructor, SharedCodeRedirectingConstructorWithBody, SharedCodeRedirectionInNonFactoryConstructor, SharedCodeSealedEnum, SharedCodeSealedMixin, SharedCodeSealedMixinClass, SharedCodeSetterConstructor, SharedCodeStackOverflow, SharedCodeStaticConstructor, SharedCodeStaticOperator, SharedCodeSuperInitializingDeclaringParameter, SharedCodeSwitchHasCaseAfterDefaultCase, SharedCodeSwitchHasMultipleDefaultCases, SharedCodeTopLevelOperator, SharedCodeTypeArgumentsOnTypeVariable, SharedCodeTypeBeforeFactory, SharedCodeTypeParameterOnConstructor, SharedCodeTypeParameterOnOperator, SharedCodeTypedefAugmentation, SharedCodeTypedefInClass, SharedCodeUnexpectedTokens, SharedCodeVarAndType, SharedCodeVarAsTypeName, SharedCodeVarReturnType, SharedCodeVariablePatternKeywordInDeclarationContext, SharedCodeVoidWithTypeArguments, SharedCodeWithBeforeExtends}

func (this SharedCode) Name() string { return sharedCodeNames[this] }

func (this SharedCode) Index() int { return int(this) }

func (this SharedCode) String() string { return "SharedCode." + sharedCodeNames[this] }

func init() {
	AsciiControlCharacter = NewTemplate("AsciiControlCharacter", withArgumentsAsciiControlCharacter)
	BinaryOperatorWrittenOut = NewTemplate("BinaryOperatorWrittenOut", withArgumentsBinaryOperatorWrittenOut)
	BuiltInIdentifierAsType = NewTemplate("BuiltInIdentifierAsType", withArgumentsBuiltInIdentifierAsType)
	BuiltInIdentifierInDeclaration = NewTemplate("BuiltInIdentifierInDeclaration", withArgumentsBuiltInIdentifierInDeclaration)
	ConflictingModifiers = NewTemplate("ConflictingModifiers", withArgumentsConflictingModifiers)
	ConstFieldWithoutInitializer = NewTemplate("ConstFieldWithoutInitializer", withArgumentsConstFieldWithoutInitializer)
	DuplicateLabelInSwitchStatement = NewTemplate("DuplicateLabelInSwitchStatement", withArgumentsDuplicateLabelInSwitchStatement)
	DuplicatedModifier = NewTemplate("DuplicatedModifier", withArgumentsDuplicatedModifier)
	ExpectedAfterButGot = NewTemplate("ExpectedAfterButGot", withArgumentsExpectedAfterButGot)
	ExpectedButGot = NewTemplate("ExpectedButGot", withArgumentsExpectedButGot)
	ExpectedButGot2 = NewTemplate("ExpectedButGot2", withArgumentsExpectedButGot2)
	ExpectedClassMember = NewTemplate("ExpectedClassMember", withArgumentsExpectedClassMember)
	ExpectedDeclaration = NewTemplate("ExpectedDeclaration", withArgumentsExpectedDeclaration)
	ExpectedEnumBody = NewTemplate("ExpectedEnumBody", withArgumentsExpectedEnumBody)
	ExpectedFunctionBody = NewTemplate("ExpectedFunctionBody", withArgumentsExpectedFunctionBody)
	ExpectedIdentifier = NewTemplate("ExpectedIdentifier", withArgumentsExpectedIdentifier)
	ExpectedIdentifierButGotKeyword = NewTemplate("ExpectedIdentifierButGotKeyword", withArgumentsExpectedIdentifierButGotKeyword)
	ExpectedInstead = NewTemplate("ExpectedInstead", withArgumentsExpectedInstead)
	ExpectedString = NewTemplate("ExpectedString", withArgumentsExpectedString)
	ExpectedToken = NewTemplate("ExpectedToken", withArgumentsExpectedToken)
	ExpectedType = NewTemplate("ExpectedType", withArgumentsExpectedType)
	ExperimentNotEnabled = NewTemplate("ExperimentNotEnabled", withArgumentsExperimentNotEnabled)
	ExperimentNotEnabledOffByDefault = NewTemplate("ExperimentNotEnabledOffByDefault", withArgumentsExperimentNotEnabledOffByDefault)
	ExtensionTypeWithAbstractMember = NewTemplate("ExtensionTypeWithAbstractMember", withArgumentsExtensionTypeWithAbstractMember)
	ExtraneousModifier = NewTemplate("ExtraneousModifier", withArgumentsExtraneousModifier)
	ExtraneousModifierInExtension = NewTemplate("ExtraneousModifierInExtension", withArgumentsExtraneousModifierInExtension)
	ExtraneousModifierInExtensionType = NewTemplate("ExtraneousModifierInExtensionType", withArgumentsExtraneousModifierInExtensionType)
	ExtraneousModifierInPrimaryConstructor = NewTemplate("ExtraneousModifierInPrimaryConstructor", withArgumentsExtraneousModifierInPrimaryConstructor)
	FastaCLIArgumentRequired = NewTemplate("FastaCLIArgumentRequired", withArgumentsFastaCLIArgumentRequired)
	FinalFieldWithoutInitializer = NewTemplate("FinalFieldWithoutInitializer", withArgumentsFinalFieldWithoutInitializer)
	IllegalPatternAssignmentVariableName = NewTemplate("IllegalPatternAssignmentVariableName", withArgumentsIllegalPatternAssignmentVariableName)
	IllegalPatternIdentifierName = NewTemplate("IllegalPatternIdentifierName", withArgumentsIllegalPatternIdentifierName)
	IllegalPatternVariableName = NewTemplate("IllegalPatternVariableName", withArgumentsIllegalPatternVariableName)
	InternalProblemStackNotEmpty = NewTemplate("InternalProblemStackNotEmpty", withArgumentsInternalProblemStackNotEmpty)
	InternalProblemUnhandled = NewTemplate("InternalProblemUnhandled", withArgumentsInternalProblemUnhandled)
	InternalProblemUnsupported = NewTemplate("InternalProblemUnsupported", withArgumentsInternalProblemUnsupported)
	InvalidConstantPatternBinary = NewTemplate("InvalidConstantPatternBinary", withArgumentsInvalidConstantPatternBinary)
	InvalidConstantPatternUnary = NewTemplate("InvalidConstantPatternUnary", withArgumentsInvalidConstantPatternUnary)
	InvalidOperator = NewTemplate("InvalidOperator", withArgumentsInvalidOperator)
	LiteralWithClass = NewTemplate("LiteralWithClass", withArgumentsLiteralWithClass)
	LiteralWithClassAndNew = NewTemplate("LiteralWithClassAndNew", withArgumentsLiteralWithClassAndNew)
	ModifierOutOfOrder = NewTemplate("ModifierOutOfOrder", withArgumentsModifierOutOfOrder)
	MultipleClauses = NewTemplate("MultipleClauses", withArgumentsMultipleClauses)
	NonAsciiIdentifier = NewTemplate("NonAsciiIdentifier", withArgumentsNonAsciiIdentifier)
	NonAsciiWhitespace = NewTemplate("NonAsciiWhitespace", withArgumentsNonAsciiWhitespace)
	OutOfOrderClauses = NewTemplate("OutOfOrderClauses", withArgumentsOutOfOrderClauses)
	PatternAssignmentDeclaresVariable = NewTemplate("PatternAssignmentDeclaresVariable", withArgumentsPatternAssignmentDeclaresVariable)
	PrimaryConstructorBodyWithModifier = NewTemplate("PrimaryConstructorBodyWithModifier", withArgumentsPrimaryConstructorBodyWithModifier)
	TypeArgumentsOnTypeVariable = NewTemplate("TypeArgumentsOnTypeVariable", withArgumentsTypeArgumentsOnTypeVariable)
	UnexpectedToken = NewTemplate("UnexpectedToken", withArgumentsUnexpectedToken)
	UnmatchedToken = NewTemplate("UnmatchedToken", withArgumentsUnmatchedToken)
	Unspecified = NewTemplate("Unspecified", withArgumentsUnspecified)
	UnsupportedOperator = NewTemplate("UnsupportedOperator", withArgumentsUnsupportedOperator)
	UnterminatedString = NewTemplate("UnterminatedString", withArgumentsUnterminatedString)
}
