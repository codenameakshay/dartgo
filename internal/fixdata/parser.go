// Package fixdata validates Dart data-driven fix files (lib/fix_data.yaml and
// lib/fix_data/**/*.yaml) with 100% Dart SDK 3.14.0 TransformSetParser parity.
package fixdata

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	diag "github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// Validate parses and validates fix_data YAML content as the Dart 3.14.0
// analysis server's ContextManagerImpl._analyzeFixDataYaml + TransformSetParser
// does. packageName is the short name of the context root folder (or "" for SDK).
// Any uncaught runtime exception (invalid UTF-8, Uri.parse FormatException,
// scanner RangeError) suppresses all diagnostics for the file and returns nil.
func Validate(content, packageName string) (diags []*diag.Diagnostic) {
	if !utf8.ValidString(content) {
		return nil
	}
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(abortParse); ok {
				diags = nil
				return
			}
			panic(r)
		}
	}()
	p := &parser{
		reporter:               diag.NewReporter(),
		packageName:            packageName,
		transformVariableScope: emptyVariableScope,
	}
	p.parse(content)
	return p.reporter.Diagnostics
}

const (
	keyArguments     = "arguments"
	keyArgumentValue = "argumentValue"
	keyBulkApply     = "bulkApply"
	keyChanges       = "changes"
	keyClass         = "class"
	keyConstant      = "constant"
	keyConstructor   = "constructor"
	keyDate          = "date"
	keyElement       = "element"
	keyEnum          = "enum"
	keyExpression    = "expression"
	keyExtends       = "extends"
	keyExtension     = "extension"
	keyExtensionType = "extensionType"
	keyField         = "field"
	keyFunction      = "function"
	keyGetter        = "getter"
	keyIf            = "if"
	keyInClass       = "inClass"
	keyInEnum        = "inEnum"
	keyInExtension   = "inExtension"
	keyInExtType     = "inExtensionType"
	keyIndex         = "index"
	keyInMixin       = "inMixin"
	keyKind          = "kind"
	keyLibrary       = "library"
	keyMethod        = "method"
	keyMixin         = "mixin"
	keyName          = "name"
	keyNewElement    = "newElement"
	keyNewLibrary    = "newLibrary"
	keyNewName       = "newName"
	keyNullability   = "nullability"
	keyOldName       = "oldName"
	keyOneOf         = "oneOf"
	keyReplaceTarget = "replaceTarget"
	keyRequiredIf    = "requiredIf"
	keySetter        = "setter"
	keyStatic        = "static"
	keyStyle         = "style"
	keyTitle         = "title"
	keyTransforms    = "transforms"
	keyTypedef       = "typedef"
	keyUris          = "uris"
	keyValue         = "value"
	keyVariable      = "variable"
	keyVariables     = "variables"
	keyVersion       = "version"

	kindAddParameter        = "addParameter"
	kindAddTypeParameter    = "addTypeParameter"
	kindChangeParameterType = "changeParameterType"
	kindFragment            = "fragment"
	kindImport              = "import"
	kindRemoveParameter     = "removeParameter"
	kindRename              = "rename"
	kindRenameParameter     = "renameParameter"
	kindReplacedBy          = "replacedBy"

	currentVersion = 1
)

var validStyles = []string{
	"optional_named",
	"optional_positional",
	"required_named",
	"required_positional",
}

var validNullabilityChanges = []string{"non_null"}

var elementKeys = []string{
	keyClass,
	keyConstant,
	keyConstructor,
	keyEnum,
	keyExtension,
	keyExtensionType,
	keyField,
	keyFunction,
	keyGetter,
	keyMethod,
	keyMixin,
	keySetter,
	keyTypedef,
	keyVariable,
}

var containerKeyMap = sync.OnceValue(func() map[string][]string {
	return map[string][]string{
		keyConstructor: {keyInClass, keyInExtType},
		keyConstant:    {keyInEnum},
		keyField:       {keyInClass, keyInExtension, keyInExtType, keyInMixin},
		keyGetter:      {keyInClass, keyInExtension, keyInExtType, keyInMixin},
		keyMethod:      {keyInClass, keyInExtension, keyInExtType, keyInMixin},
		keySetter:      {keyInClass, keyInExtension, keyInExtType, keyInMixin},
	}
})

var compatibleReplacementTypes = sync.OnceValue(buildCompatibleReplacementTypes)

func buildCompatibleReplacementTypes() map[string]map[string]bool {
	types := map[string]map[string]bool{}
	addSet := func(kinds ...string) {
		for _, k := range kinds {
			if types[k] == nil {
				types[k] = map[string]bool{}
			}
			for _, other := range kinds {
				types[k][other] = true
			}
		}
	}
	addSet(keyConstructor)
	addSet(keyFunction, keyMethod)
	addSet(keyGetter, keyMethod)
	addSet(keyConstant, keyField, keyGetter, keyVariable)
	addSet(keyField, keySetter, keyVariable)
	addSet(keyClass, keyEnum, keyExtensionType, keyMixin, keyTypedef)
	return types
}

type variableScope struct {
	enclosing *variableScope
	defined   map[string]bool
}

var emptyVariableScope = &variableScope{}

func (s *variableScope) lookup(name string) bool {
	for cur := s; cur != nil; cur = cur.enclosing {
		if cur.defined[name] {
			return true
		}
	}
	return false
}

type errorContext struct {
	key        string
	parentNode *project.Node
}

type elementDescriptor struct {
	kind string
}

type codeTemplate struct {
	hasRequiredIf bool
}

type parser struct {
	reporter                *diag.Reporter
	packageName             string
	plain                   map[*project.Node]bool
	elementBeingTransformed *elementDescriptor
	transformVariableScope  *variableScope
	parameterModifications  int
}

func (p *parser) parse(content string) {
	node := p.parseYAML(content)
	if node == nil {
		return
	}
	p.translateTransformSet(node)
}

func (p *parser) parseYAML(content string) *project.Node {
	node, plain, err := project.ParseYAMLNodeWithPlain(content)
	if err != nil {
		if offset, length, msg, ok := project.YAMLSyntaxError(err); ok {
			p.reporter.Report(
				diag.YamlSyntaxError.WithArguments()(msg).AtOffset(length, offset),
			)
			return nil
		}
		// Non-YamlException errors (RangeError, FormatException, invalid UTF-8)
		// escape _parseYaml in Dart and are caught by _analyzeFixDataYaml.
		panic(abortParse{})
	}
	p.plain = plain
	return node
}

func (p *parser) offsetOfString(n *project.Node) int {
	if p.plain[n] {
		return n.Offset()
	}
	return n.Offset() + 1
}

func nodeType(n *project.Node) string {
	switch n.Kind {
	case project.ScalarNode:
		switch n.Value.(type) {
		case nil:
			return "Null"
		case bool:
			return "bool"
		case int:
			return "int"
		case float64:
			return "double"
		case string:
			return "String"
		}
		return "Null"
	case project.ListNode:
		return "List"
	case project.MapNode:
		return "Map"
	}
	return ""
}

func (p *parser) reportError(d diag.LocatableDiagnostic, n *project.Node) {
	p.reporter.Report(d.At(n))
}

func (p *parser) reportInvalidValue(n *project.Node, ctx errorContext, expectedType string) {
	p.reportError(
		diag.InvalidValue.WithArguments()(ctx.key, expectedType, nodeType(n)),
		n,
	)
}

func (p *parser) reportInvalidValueOneOf(n *project.Node, ctx errorContext, allowedValues []string) {
	p.reportError(
		diag.InvalidValueOneOf.WithArguments()(ctx.key, quotedAndCommaSeparatedWithOr(allowedValues)),
		n,
	)
}

func (p *parser) reportMissingKey(ctx errorContext) {
	p.reportError(diag.MissingKey.WithArguments()(ctx.key), ctx.parentNode)
}

func (p *parser) reportUnsupportedKeys(m *project.Node, validKeys map[string]bool) {
	for _, keyNode := range m.Keys {
		if key, ok := p.translateKey(keyNode); ok && !validKeys[key] {
			p.reportError(diag.UnsupportedKey.WithArguments()(key), keyNode)
		}
	}
}

type singleKeyTranslator[T any] struct {
	keys      []string
	translate func(key string, value *project.Node) (T, bool)
}

type singleKeyEntry[T any] struct {
	keyNode    *project.Node
	valueNode  *project.Node
	key        string
	translator func(key string, value *project.Node) (T, bool)
}

func singleKey[T any](
	p *parser,
	m *project.Node,
	translators []singleKeyTranslator[T],
	errorNode *project.Node,
	required bool,
) (T, bool) {
	var zero T
	var entries []singleKeyEntry[T]
	for i, keyNode := range m.Keys {
		if key, ok := keyNode.String(); ok {
			valNode := m.Vals[i]
			for _, tr := range translators {
				if slices.Contains(tr.keys, key) {
					entries = append(entries, singleKeyEntry[T]{
						keyNode:    keyNode,
						valueNode:  valNode,
						key:        key,
						translator: tr.translate,
					})
					break
				}
			}
		}
	}
	if len(entries) == 0 {
		if required {
			var allKeys []string
			for _, tr := range translators {
				allKeys = append(allKeys, tr.keys...)
			}
			p.reportError(
				diag.MissingOneOfMultipleKeys.WithArguments()(quotedAndCommaSeparatedWithOr(allKeys)),
				errorNode,
			)
		}
		return zero, false
	}
	first := entries[0]
	for _, extra := range entries[1:] {
		p.reportError(
			diag.ConflictingKey.WithArguments()(extra.key, first.key),
			extra.keyNode,
		)
	}
	return first.translator(first.key, first.valueNode)
}

func (p *parser) translateTransformSet(node *project.Node) {
	if node.Kind == project.MapNode {
		p.reportUnsupportedKeys(node, map[string]bool{
			keyTransforms: true,
			keyVersion:    true,
		})
		versionNode := node.ValueAt(keyVersion)
		version, ok := p.translateInteger(versionNode, errorContext{keyVersion, node})
		if versionNode == nil || !ok {
			return
		}
		if version < 1 || version > currentVersion {
			p.reportError(diag.UnsupportedVersion, versionNode)
			return
		}
		p.translateList(node.ValueAt(keyTransforms), errorContext{keyTransforms, node}, p.translateTransform)
		return
	}
	if node.IsNullScalar() {
		return
	}
	p.reportError(
		diag.InvalidValue.WithArguments()("file", "Map", nodeType(node)),
		node,
	)
}

func (p *parser) translateTransform(node *project.Node, ctx errorContext) bool {
	if node.Kind != project.MapNode {
		p.reportInvalidValue(node, ctx, "Map")
		return false
	}
	if sdkver.Before(3, 13, 0) {
		// Dart 3.13.0 introduced library transforms and the early return on missing title/date.
		p.reportUnsupportedKeys(node, map[string]bool{
			keyBulkApply: true,
			keyChanges:   true,
			keyDate:      true,
			keyElement:   true,
			keyOneOf:     true,
			keyTitle:     true,
			keyVariables: true,
		})
		_, titleOK := p.translateString(node.ValueAt(keyTitle), errorContext{keyTitle, node}, true)
		dateOK := p.translateDate(node.ValueAt(keyDate), errorContext{keyDate, node})
		p.translateBool(node.ValueAt(keyBulkApply), errorContext{keyBulkApply, node}, false)
		elemOK := p.translateElementTransform(node, ctx)
		return titleOK && dateOK && elemOK
	}
	p.reportUnsupportedKeys(node, map[string]bool{
		keyBulkApply: true,
		keyChanges:   true,
		keyDate:      true,
		keyElement:   true,
		keyLibrary:   true,
		keyOneOf:     true,
		keyTitle:     true,
		keyVariables: true,
	})
	_, titleOK := p.translateString(node.ValueAt(keyTitle), errorContext{keyTitle, node}, true)
	dateOK := p.translateDate(node.ValueAt(keyDate), errorContext{keyDate, node})
	p.translateBool(node.ValueAt(keyBulkApply), errorContext{keyBulkApply, node}, false)
	if !titleOK || !dateOK {
		return false
	}
	elementNode := node.ValueAt(keyElement)
	libraryNode := node.ValueAt(keyLibrary)
	if libraryNode == nil && elementNode == nil {
		p.reportError(
			diag.MissingOneOfMultipleKeys.WithArguments()(quotedAndCommaSeparatedWithOr([]string{keyElement, keyLibrary})),
			node,
		)
		return false
	}
	if libraryNode != nil && elementNode != nil {
		p.reportError(
			diag.ConflictingKey.WithArguments()(keyElement, keyLibrary),
			node,
		)
		return false
	}
	if elementNode != nil {
		return p.translateElementTransform(node, ctx)
	}
	return p.translateLibraryTransform(node)
}

func (p *parser) translateElementTransform(node *project.Node, ctx errorContext) bool {
	element := p.translateElement(node.ValueAt(keyElement), errorContext{keyElement, node})
	p.elementBeingTransformed = element
	p.transformVariableScope = p.translateTemplateVariables(node.ValueAt(keyVariables), errorContext{keyVariables, node})
	_, selectorOK := singleKey[bool](
		p,
		node,
		[]singleKeyTranslator[bool]{
			{
				keys: []string{keyChanges},
				translate: func(_ string, value *project.Node) (bool, bool) {
					_, ok := p.translateList(value, errorContext{keyChanges, node}, p.translateChange)
					if !ok {
						p.parameterModifications = 0
						return false, false
					}
					p.parameterModifications = 0
					return true, true
				},
			},
			{
				keys: []string{keyOneOf},
				translate: func(_ string, value *project.Node) (bool, bool) {
					ok := p.translateConditionalChanges(value, errorContext{keyOneOf, node})
					return ok, ok
				},
			},
		},
		// Quirk #3: SDK reports missing_one_of_multiple_keys on context.parentNode (root map).
		ctx.parentNode,
		true,
	)
	p.transformVariableScope = emptyVariableScope
	return element != nil && selectorOK
}

func (p *parser) translateLibraryTransform(node *project.Node) bool {
	library := p.translateLibrary(node.ValueAt(keyLibrary), errorContext{keyLibrary, node})
	if library == nil {
		return false
	}
	p.elementBeingTransformed = library
	changesNode := node.ValueAt(keyChanges)
	if changesNode == nil {
		p.reportError(diag.MissingKey.WithArguments()(keyChanges), node)
		return false
	}
	count, ok := p.translateList(changesNode, errorContext{keyChanges, node}, p.translateReplacedByChangeLibrary)
	if !ok {
		return false
	}
	if count > 1 {
		p.reportError(
			diag.InvalidChangeForKind.WithArguments()(kindReplacedBy, library.kind),
			changesNode,
		)
		return false
	}
	return true
}

func (p *parser) translateElement(node *project.Node, ctx errorContext) *elementDescriptor {
	if node == nil {
		p.reportMissingKey(ctx)
		return nil
	}
	if node.Kind != project.MapNode {
		p.reportInvalidValue(node, ctx, "Map")
		return nil
	}
	// Quirk #8: _translateElement intentionally does NOT call _reportUnsupportedKeys.
	urisNode := node.ValueAt(keyUris)
	uriCount, urisOK := p.translateList(urisNode, errorContext{keyUris, node}, p.translateURIListElem)

	type kv struct {
		key string
		val *project.Node
	}
	pair, ok := singleKey[kv](
		p,
		node,
		[]singleKeyTranslator[kv]{
			{
				keys: elementKeys,
				translate: func(key string, val *project.Node) (kv, bool) {
					return kv{key, val}, true
				},
			},
		},
		node,
		true,
	)
	if !ok {
		return nil
	}
	elementKey := pair.key
	if _, ok := p.translateString(pair.val, errorContext{elementKey, node}, true); !ok {
		return nil
	}
	componentsLen := 1
	staticNode := node.ValueAt(keyStatic)
	if validContainerKeys, hasContainer := containerKeyMap()[elementKey]; hasContainer {
		_, containerOK := singleKey[string](
			p,
			node,
			[]singleKeyTranslator[string]{
				{
					keys: validContainerKeys,
					translate: func(key string, val *project.Node) (string, bool) {
						return p.translateString(val, errorContext{key, node}, false)
					},
				},
			},
			node,
			false,
		)
		if !containerOK {
			if elementKey == keyConstructor || elementKey == keyConstant || elementKey == keyMethod || elementKey == keyField {
				p.reportError(
					diag.MissingOneOfMultipleKeys.WithArguments()(quotedAndCommaSeparatedWithOr(validContainerKeys)),
					node,
				)
				return nil
			}
		} else {
			componentsLen++
		}
		if staticNode != nil {
			if _, ok := p.translateBool(staticNode, errorContext{keyStatic, node}, true); ok {
				if componentsLen == 1 {
					p.reportError(diag.UnsupportedStatic, node.KeyAt(keyStatic))
				}
			}
		}
	} else if staticNode != nil {
		p.reportError(diag.UnsupportedStatic, node.KeyAt(keyStatic))
	}
	if !urisOK {
		return nil
	}
	if uriCount == 0 {
		if urisNode.Kind == project.ListNode && len(urisNode.List) == 0 {
			p.reportError(diag.MissingUri, urisNode)
		}
		return nil
	}
	return &elementDescriptor{kind: elementKey}
}

func (p *parser) translateLibrary(node *project.Node, ctx errorContext) *elementDescriptor {
	if node == nil {
		p.reportMissingKey(ctx)
		return nil
	}
	if node.Kind == project.ScalarNode {
		if _, ok := node.String(); !ok {
			p.reportInvalidValue(node, ctx, "String")
			return nil
		}
		if p.translateURI(node, ctx, true) {
			return &elementDescriptor{kind: keyLibrary}
		}
		return nil
	}
	p.reportInvalidValue(node, ctx, "ElementDescriptor")
	return nil
}

func (p *parser) translateChange(node *project.Node, ctx errorContext) bool {
	if node.Kind != project.MapNode {
		p.reportInvalidValue(node, ctx, "Map")
		return false
	}
	kindNode := node.ValueAt(keyKind)
	kindCtx := errorContext{keyKind, node}
	kind, ok := p.translateString(kindNode, kindCtx, true)
	if kindNode == nil || !ok {
		return false
	}
	switch kind {
	case kindAddParameter:
		p.translateAddParameterChange(node)
		return false
	case kindAddTypeParameter:
		return p.translateAddTypeParameterChange(node)
	case kindRemoveParameter:
		p.translateRemoveParameterChange(node)
		return false
	case kindChangeParameterType:
		p.translateChangeParameterTypeChange(node)
		return false
	case kindRename:
		return p.translateRenameChange(node)
	case kindRenameParameter:
		return p.translateRenameParameterChange(node)
	case kindReplacedBy:
		return p.translateReplacedByChange(node)
	}
	// Quirk #4: changeParameterType is accepted above but omitted from allowedValues.
	p.reportInvalidValueOneOf(kindNode, kindCtx, []string{
		kindAddParameter,
		kindAddTypeParameter,
		kindRemoveParameter,
		kindRename,
		kindRenameParameter,
		kindReplacedBy,
	})
	return false
}

func (p *parser) translateAddParameterChange(node *project.Node) {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyArgumentValue: true,
		keyIndex:         true,
		keyKind:          true,
		keyName:          true,
		keyStyle:         true,
	})
	if _, ok := p.translateInteger(node.ValueAt(keyIndex), errorContext{keyIndex, node}); !ok {
		return
	}
	if _, ok := p.translateString(node.ValueAt(keyName), errorContext{keyName, node}, true); !ok {
		return
	}
	styleNode := node.ValueAt(keyStyle)
	style, ok := p.translateString(styleNode, errorContext{keyStyle, node}, true)
	if styleNode == nil || !ok {
		return
	}
	if !slices.Contains(validStyles, style) {
		p.reportError(
			diag.InvalidParameterStyle.WithArguments()(quotedAndCommaSeparatedWithOr(validStyles)),
			styleNode,
		)
		return
	}
	isRequired := strings.HasPrefix(style, "required_")
	argValNode := node.ValueAt(keyArgumentValue)
	argVal := p.translateCodeTemplate(argValNode, errorContext{keyArgumentValue, node}, true, true)
	if isRequired && argVal == nil {
		return
	}
	if argVal != nil && argVal.hasRequiredIf {
		if style != "optional_named" {
			reqVal := argValNode.ValueAt(keyRequiredIf)
			keyNode := keyAtValue(argValNode, reqVal)
			p.reportError(diag.InvalidRequiredIf, keyNode)
			return
		}
	}
	p.parameterModifications++
}

func keyAtValue(m *project.Node, val *project.Node) *project.Node {
	for i, v := range m.Vals {
		if v == val {
			return m.Keys[i]
		}
	}
	return m.KeyAt(keyRequiredIf)
}

func (p *parser) translateAddTypeParameterChange(node *project.Node) bool {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyExtends:       true,
		keyIndex:         true,
		keyKind:          true,
		keyName:          true,
		keyArgumentValue: true,
	})
	_, indexOK := p.translateInteger(node.ValueAt(keyIndex), errorContext{keyIndex, node})
	_, nameOK := p.translateString(node.ValueAt(keyName), errorContext{keyName, node}, true)
	p.translateCodeTemplate(node.ValueAt(keyExtends), errorContext{keyExtends, node}, false, false)
	argVal := p.translateCodeTemplate(node.ValueAt(keyArgumentValue), errorContext{keyArgumentValue, node}, false, true)
	return indexOK && nameOK && argVal != nil
}

func (p *parser) translateChangeParameterTypeChange(node *project.Node) {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyArgumentValue: true,
		keyIndex:         true,
		keyKind:          true,
		keyName:          true,
		keyNullability:   true,
	})
	_, refOK := singleKey[bool](
		p,
		node,
		[]singleKeyTranslator[bool]{
			{
				keys: []string{keyIndex},
				translate: func(_ string, val *project.Node) (bool, bool) {
					_, ok := p.translateInteger(val, errorContext{keyIndex, node})
					return ok, ok
				},
			},
			{
				keys: []string{keyName},
				translate: func(_ string, val *project.Node) (bool, bool) {
					_, ok := p.translateString(val, errorContext{keyName, node}, true)
					return ok, ok
				},
			},
		},
		node,
		true,
	)
	if !refOK {
		return
	}
	nullabilityNode := node.ValueAt(keyNullability)
	nullability, ok := p.translateString(nullabilityNode, errorContext{keyNullability, node}, true)
	if !ok {
		return
	}
	if !slices.Contains(validNullabilityChanges, nullability) {
		p.reportError(
			diag.InvalidValueOneOf.WithArguments()(keyNullability, quotedAndCommaSeparatedWithOr(validNullabilityChanges)),
			nullabilityNode,
		)
		return
	}
	p.translateCodeTemplate(node.ValueAt(keyArgumentValue), errorContext{keyArgumentValue, node}, false, true)
	p.parameterModifications++
}

func (p *parser) translateRemoveParameterChange(node *project.Node) {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyIndex: true,
		keyKind:  true,
		keyName:  true,
	})
	_, refOK := singleKey[bool](
		p,
		node,
		[]singleKeyTranslator[bool]{
			{
				keys: []string{keyIndex},
				translate: func(_ string, val *project.Node) (bool, bool) {
					_, ok := p.translateInteger(val, errorContext{keyIndex, node})
					return ok, ok
				},
			},
			{
				keys: []string{keyName},
				translate: func(_ string, val *project.Node) (bool, bool) {
					_, ok := p.translateString(val, errorContext{keyName, node}, true)
					return ok, ok
				},
			},
		},
		node,
		true,
	)
	if !refOK {
		return
	}
	p.parameterModifications++
}

func (p *parser) translateRenameChange(node *project.Node) bool {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyKind:    true,
		keyNewName: true,
	})
	_, ok := p.translateString(node.ValueAt(keyNewName), errorContext{keyNewName, node}, true)
	return ok
}

func (p *parser) translateRenameParameterChange(node *project.Node) bool {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyKind:    true,
		keyNewName: true,
		keyOldName: true,
	})
	_, oldOK := p.translateString(node.ValueAt(keyOldName), errorContext{keyOldName, node}, true)
	_, newOK := p.translateString(node.ValueAt(keyNewName), errorContext{keyNewName, node}, true)
	return oldOK && newOK
}

func (p *parser) translateReplacedByChange(node *project.Node) bool {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyArguments:     true,
		keyKind:          true,
		keyNewElement:    true,
		keyReplaceTarget: true,
	})
	newElemNode := node.ValueAt(keyNewElement)
	newElem := p.translateElement(newElemNode, errorContext{keyNewElement, node})
	if newElem == nil {
		return false
	}
	if oldElem := p.elementBeingTransformed; oldElem != nil {
		compatible := compatibleReplacementTypes()[oldElem.kind]
		if compatible == nil {
			p.reportError(
				diag.InvalidChangeForKind.WithArguments()(kindReplacedBy, oldElem.kind),
				newElemNode,
			)
			return false
		}
		if !compatible[newElem.kind] {
			p.reportError(
				diag.IncompatibleElementKind.WithArguments()(oldElem.kind, newElem.kind),
				newElemNode,
			)
			return false
		}
	}
	if replaceTargetNode := node.ValueAt(keyReplaceTarget); replaceTargetNode != nil {
		p.translateBool(replaceTargetNode, errorContext{keyReplaceTarget, node}, true)
	}
	if argumentsNode := node.ValueAt(keyArguments); argumentsNode != nil {
		p.translateList(argumentsNode, errorContext{keyArguments, node}, func(elem *project.Node, ctx errorContext) bool {
			return p.translateCodeTemplate(elem, ctx, false, true) != nil
		})
	}
	return true
}

func (p *parser) translateReplacedByChangeLibrary(node *project.Node, _ errorContext) bool {
	if node.Kind != project.MapNode {
		// Quirk #5: silently returns null (no error) when a list entry is not a Map.
		return false
	}
	p.reportUnsupportedKeys(node, map[string]bool{
		keyKind:       true,
		keyNewLibrary: true,
	})
	kindNode := node.ValueAt(keyKind)
	changeKey, ok := p.translateString(kindNode, errorContext{keyKind, node}, true)
	if !ok {
		return false
	}
	if changeKey != kindReplacedBy {
		// Quirk #5: reports literal 'replacedBy' as changeKind (not actual changeKey).
		p.reportError(
			diag.InvalidChangeForKind.WithArguments()(kindReplacedBy, keyLibrary),
			kindNode,
		)
		return false
	}
	return p.translateLibrary(node.ValueAt(keyNewLibrary), errorContext{keyNewLibrary, node}) != nil
}

func (p *parser) translateConditionalChanges(node *project.Node, ctx errorContext) bool {
	if node.Kind != project.ListNode {
		p.reportInvalidValue(node, ctx, "List")
		return false
	}
	for _, elem := range node.List {
		p.translateConditionalChange(elem, ctx)
	}
	return true
}

func (p *parser) translateConditionalChange(node *project.Node, ctx errorContext) {
	if node.Kind != project.MapNode {
		p.reportInvalidValue(node, ctx, "Map")
		return
	}
	p.reportUnsupportedKeys(node, map[string]bool{
		keyIf:      true,
		keyChanges: true,
	})
	exprNode := node.ValueAt(keyIf)
	exprText, exprOK := p.translateString(exprNode, errorContext{keyIf, node}, true)
	_, changesOK := p.translateList(node.ValueAt(keyChanges), errorContext{keyChanges, node}, p.translateChange)
	p.parameterModifications = 0
	if exprNode != nil && exprNode.Kind == project.ScalarNode && exprOK && changesOK {
		newCodeFragmentParser(p.reporter, p.transformVariableScope).
			parseCondition(exprText, p.offsetOfString(exprNode))
	}
}

func (p *parser) translateCodeTemplate(node *project.Node, ctx errorContext, canBeConditionallyRequired, required bool) *codeTemplate {
	if node == nil {
		if required {
			p.reportMissingKey(ctx)
		}
		return nil
	}
	if node.Kind != project.MapNode {
		p.reportInvalidValue(node, ctx, "Map")
		return nil
	}
	if canBeConditionallyRequired {
		p.reportUnsupportedKeys(node, map[string]bool{
			keyExpression: true,
			keyRequiredIf: true,
			keyVariables:  true,
		})
	} else {
		p.reportUnsupportedKeys(node, map[string]bool{
			keyExpression: true,
			keyVariables:  true,
		})
	}
	exprNode := node.ValueAt(keyExpression)
	template, templateOK := p.translateString(exprNode, errorContext{keyExpression, node}, true)
	scope := p.translateTemplateVariables(node.ValueAt(keyVariables), errorContext{keyVariables, node})
	hasRequiredIf := false
	if canBeConditionallyRequired {
		reqNode := node.ValueAt(keyRequiredIf)
		reqText, reqOK := p.translateString(reqNode, errorContext{keyRequiredIf, node}, false)
		if reqNode != nil && reqNode.Kind == project.ScalarNode && reqOK {
			if !newCodeFragmentParser(p.reporter, scope).parseCondition(reqText, p.offsetOfString(reqNode)) {
				return nil
			}
			hasRequiredIf = true
		}
	}
	if exprNode == nil || exprNode.Kind != project.ScalarNode || !templateOK {
		return nil
	}
	p.extractTemplateComponents(template, scope, p.offsetOfString(exprNode))
	return &codeTemplate{hasRequiredIf: hasRequiredIf}
}

func (p *parser) extractTemplateComponents(template string, scope *variableScope, templateOffset int) {
	u16 := encodeUTF16(template)
	openComp := []uint16{'{', '%'}
	closeComp := []uint16{'%', '}'}
	textStart := 0
	variableStart := indexOfU16(u16, openComp, 0)
	for variableStart >= 0 {
		endIndex := indexOfU16(u16, closeComp, variableStart+2)
		if endIndex < 0 {
			p.reporter.Report(diag.MissingTemplateEnd.AtOffset(2, templateOffset+variableStart))
			return
		}
		nameU16 := dartTrimU16(u16[variableStart+2 : endIndex])
		name := decodeUTF16(nameU16)
		if !scope.lookup(name) {
			nameOff := indexOfU16(u16, nameU16, variableStart)
			p.reporter.Report(
				diag.UndefinedVariable.WithArguments()(name).
					AtOffset(len(nameU16), templateOffset+nameOff),
			)
		}
		textStart = endIndex + 2
		variableStart = indexOfU16(u16, openComp, textStart)
	}
}

func (p *parser) translateTemplateVariables(node *project.Node, ctx errorContext) *variableScope {
	if node == nil {
		return p.transformVariableScope
	}
	if node.Kind != project.MapNode {
		p.reportInvalidValue(node, ctx, "Map")
		return p.transformVariableScope
	}
	defined := map[string]bool{}
	for i, keyNode := range node.Keys {
		if name, ok := p.translateKey(keyNode); ok {
			if p.translateValueGenerator(node.Vals[i], errorContext{name, node}) {
				defined[name] = true
			}
		}
	}
	return &variableScope{enclosing: p.transformVariableScope, defined: defined}
}

func (p *parser) translateValueGenerator(node *project.Node, ctx errorContext) bool {
	if node == nil {
		p.reportMissingKey(ctx)
		return false
	}
	if node.Kind != project.MapNode {
		p.reportInvalidValue(node, ctx, "Map")
		return false
	}
	kindNode := node.ValueAt(keyKind)
	kindCtx := errorContext{keyKind, node}
	kind, ok := p.translateString(kindNode, kindCtx, true)
	if kindNode == nil || !ok {
		return false
	}
	switch kind {
	case kindFragment:
		return p.translateCodeFragment(node)
	case kindImport:
		return p.translateImportValue(node)
	}
	p.reportInvalidValueOneOf(kindNode, kindCtx, []string{kindFragment, kindImport})
	return false
}

func (p *parser) translateCodeFragment(node *project.Node) bool {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyKind:  true,
		keyValue: true,
	})
	valueNode := node.ValueAt(keyValue)
	val, ok := p.translateString(valueNode, errorContext{keyValue, node}, true)
	if valueNode == nil || valueNode.Kind != project.ScalarNode || !ok {
		return false
	}
	return newCodeFragmentParser(p.reporter, nil).parseAccessors(val, p.offsetOfString(valueNode))
}

func (p *parser) translateImportValue(node *project.Node) bool {
	p.reportUnsupportedKeys(node, map[string]bool{
		keyKind: true,
		keyName: true,
		keyUris: true,
	})
	urisNode := node.ValueAt(keyUris)
	uriCount, urisOK := p.translateList(urisNode, errorContext{keyUris, node}, p.translateURIListElem)
	_, nameOK := p.translateString(node.ValueAt(keyName), errorContext{keyName, node}, true)
	if !urisOK || !nameOK {
		return false
	}
	if uriCount == 0 {
		if urisNode.Kind == project.ListNode && len(urisNode.List) == 0 {
			p.reportError(diag.MissingUri, urisNode)
		}
		return false
	}
	return true
}

func (p *parser) translateList(node *project.Node, ctx errorContext, elemFn func(*project.Node, errorContext) bool) (int, bool) {
	if node == nil {
		p.reportMissingKey(ctx)
		return 0, false
	}
	if node.Kind != project.ListNode {
		p.reportInvalidValue(node, ctx, "List")
		return 0, false
	}
	count := 0
	for _, elem := range node.List {
		if elemFn(elem, ctx) {
			count++
		}
	}
	return count, true
}

func (p *parser) translateKey(node *project.Node) (string, bool) {
	if node.Kind == project.ScalarNode {
		if s, ok := node.String(); ok {
			return s, true
		}
	}
	p.reportError(diag.InvalidKey.WithArguments()(nodeType(node)), node)
	return "", false
}

func (p *parser) translateString(node *project.Node, ctx errorContext, required bool) (string, bool) {
	if node == nil {
		if required {
			p.reportMissingKey(ctx)
		}
		return "", false
	}
	if node.Kind == project.ScalarNode {
		if s, ok := node.String(); ok {
			return s, true
		}
	}
	p.reportInvalidValue(node, ctx, "String")
	return "", false
}

func (p *parser) translateInteger(node *project.Node, ctx errorContext) (int, bool) {
	if node == nil {
		p.reportMissingKey(ctx)
		return 0, false
	}
	if node.Kind == project.ScalarNode {
		if v, ok := node.Value.(int); ok {
			return v, true
		}
	}
	p.reportInvalidValue(node, ctx, "int")
	return 0, false
}

func (p *parser) translateBool(node *project.Node, ctx errorContext, required bool) (bool, bool) {
	if node == nil {
		if required {
			p.reportMissingKey(ctx)
		}
		return false, false
	}
	if node.Kind == project.ScalarNode {
		if b, ok := node.Bool(); ok {
			return b, true
		}
	}
	p.reportInvalidValue(node, ctx, "boolean")
	return false, false
}

func (p *parser) translateDate(node *project.Node, ctx errorContext) bool {
	if node == nil {
		p.reportMissingKey(ctx)
		return false
	}
	if node.Kind == project.ScalarNode {
		if s, ok := node.String(); ok && dartDateValid(s) {
			return true
		}
	}
	p.reportInvalidValue(node, ctx, "Date")
	return false
}

func (p *parser) translateURIListElem(node *project.Node, ctx errorContext) bool {
	return p.translateURI(node, ctx, true)
}

func (p *parser) translateURI(node *project.Node, ctx errorContext, required bool) bool {
	if node == nil {
		if required {
			p.reportMissingKey(ctx)
		}
		return false
	}
	if node.Kind == project.ScalarNode {
		if value, ok := node.String(); ok {
			if p.packageName != "" && !strings.HasPrefix(value, "dart:") && !strings.HasPrefix(value, "package:") {
				value = "package:" + p.packageName + "/" + value
			}
			if _, err := project.ParseURI(value); err != nil {
				// Matches uncaught Uri.parse FormatException in Dart.
				panic(abortParse{})
			}
			return true
		}
	}
	p.reportInvalidValue(node, ctx, "URI")
	return false
}

// quotedAndCommaSeparatedWithOr mirrors Dart analyzer's StringExtension:
// 0 -> "", 1 -> "'a'", 2 -> "'a' or 'b'", 3+ -> "'a', 'b', or 'c'".
func quotedAndCommaSeparatedWithOr(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return "'" + items[0] + "'"
	case 2:
		return "'" + items[0] + "' or '" + items[1] + "'"
	}
	var b strings.Builder
	for i := 0; i < len(items)-1; i++ {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteByte('\'')
		b.WriteString(items[i])
		b.WriteByte('\'')
	}
	b.WriteString(", or '")
	b.WriteString(items[len(items)-1])
	b.WriteByte('\'')
	return b.String()
}

var dartDateRe = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(
		`^([+-]?\d{4,6})-?(\d\d)-?(\d\d)(?:[ T](\d\d)(?::?(\d\d)(?::?(\d\d)(?:[.,](\d+))?)?)?( ?[zZ]| ?([-+])(\d\d)(?::?(\d\d))?)?)?$`,
	)
})

const maxDateTimeMillis int64 = 8640000000000000

// dartDateValid checks whether s is accepted by Dart 3.14.0's DateTime.parse.
func dartDateValid(s string) bool {
	m := dartDateRe().FindStringSubmatch(s)
	if m == nil {
		return false
	}
	parseIntOrZero := func(str string) int {
		if str == "" {
			return 0
		}
		v, _ := strconv.Atoi(str)
		return v
	}
	years := parseIntOrZero(m[1])
	month := parseIntOrZero(m[2])
	day := parseIntOrZero(m[3])
	hour := parseIntOrZero(m[4])
	minute := parseIntOrZero(m[5])
	second := parseIntOrZero(m[6])
	micro := 0
	if frac := m[7]; frac != "" {
		for i := 0; i < 6; i++ {
			micro *= 10
			if i < len(frac) {
				micro += int(frac[i] - '0')
			}
		}
	}
	msPart := micro / 1000
	usPart := micro % 1000
	loc := time.Local
	if m[8] != "" {
		loc = time.UTC
		if tzSign := m[9]; tzSign != "" {
			sign := 1
			if tzSign == "-" {
				sign = -1
			}
			diff := parseIntOrZero(m[10])*60 + parseIntOrZero(m[11])
			minute -= sign * diff
		}
	}
	t := time.Date(years, time.Month(month), day, hour, minute, second, (msPart*1000+usPart)*1000, loc)
	ms := t.Unix()*1000 + int64(t.Nanosecond()/1_000_000)
	if ms < -maxDateTimeMillis || ms > maxDateTimeMillis {
		return false
	}
	if ms == maxDateTimeMillis && (t.Nanosecond()%1_000_000) != 0 {
		return false
	}
	return true
}

func indexOfU16(haystack, needle []uint16, start int) int {
	if start < 0 {
		start = 0
	}
	if len(needle) == 0 {
		if start <= len(haystack) {
			return start
		}
		return -1
	}
	limit := len(haystack) - len(needle)
	for i := start; i <= limit; i++ {
		match := true
		for j := range needle {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// dartTrimU16 mirrors Dart's String.trim() on UTF-16 code units.
func dartTrimU16(u []uint16) []uint16 {
	isSpace := func(c uint16) bool {
		return (c >= 0x09 && c <= 0x0D) || c == 0x20 || c == 0x85 || c == 0xA0 ||
			c == 0x1680 || (c >= 0x2000 && c <= 0x200A) || c == 0x2028 || c == 0x2029 ||
			c == 0x202F || c == 0x205F || c == 0x3000 || c == 0xFEFF
	}
	for len(u) > 0 && isSpace(u[0]) {
		u = u[1:]
	}
	for len(u) > 0 && isSpace(u[len(u)-1]) {
		u = u[:len(u)-1]
	}
	return u
}
