#!/usr/bin/env python3
"""Third postgen pass: the hand fixes of single call sites, as literal replacements.

Run by build.sh gen after postgen.py and gofmt; each replacement must apply once
(an unapplied one is reported, which means the translation changed under it).
"""
import os
import re
import sys

ROOT = os.path.dirname(os.path.abspath(__file__))

# (file, old, new)
FIXES = [
    ('error_verifier.go', 'var languageVersionToken LanguageVersionToken = node.LanguageVersionToken()',
     'var languageVersionToken LanguageVersionToken = languageVersionToken(node)'),
    ('best_practices_verifier.go',
     'rtAsNil[Declaration](rtAsNil[ASTAstNode](expression.ThisOrAncestorMatching(func(e ASTAstNode) bool {\n\t\t\treturn rtIs[FunctionDeclaration](e) || rtIs[MethodDeclaration](e)\n\t\t})))',
     'ast.ThisOrAncestorMatching[Declaration](expression, func(e ast.Node) bool {\n\t\t\treturn rtIs[FunctionDeclaration](e) || rtIs[MethodDeclaration](e)\n\t\t})'),
    ('must_call_super_verifier.go', 'rtTodo[[]InterfaceElement]("core creation Queue.new")', 'nil'),
    ('error_verifier.go', 'rtStr(rtTodo[any]("core creation BigInt.from"))', 'nearestValidDoubleString(source)'),
    ('deprecated_functionality_verifier.go', 'len(rtTodo[[]Argument]("core method List.whereNotType"))',
     'len(rtWhere(superConstructorArguments, func(a Argument) bool { return !rtIs[NamedArgument](a) }))'),
    ('unicode_text_verifier.go', 'rtTodo[string]("core method int.toRadixString")', 'strconv.FormatInt(int64(codeUnit), 16)'),
    ('widget_preview_verifier.go', 'rtTodo[string]("core method String.replaceFirst")', 'strings.TrimLeft(node.Name(), "_")'),
    ('language_version_override_verifier.go', 'var match any = rtTodo[any]("core method RegExp.firstMatch")',
     'var match []int = LanguageVersionOverrideVerifier__overrideCommentLine.FindStringIndex(lexeme)'),
    ('language_version_override_verifier.go', 'rtTodo[int]("core property RegExpMatch.end")', 'match[1]'),
]

# (file, method): methods dropped with their interface lines; analysis-options
# diagnostics are not the verifiers' business.
DROP = [
    ('diagnostic_factory.go', 'IncompatibleLint'),
    ('diagnostic_factory.go', 'IncompatibleLintFiles'),
    ('diagnostic_factory.go', 'IncompatibleLintIncluded'),
]

# (file, regex, replacement)
FILE_REGEX = [
    # the reporter's source is internal/diagnostic's
    ('diagnostic_factory.go', r'\bsource Source\b', 'source diagnostic.Source'),
    # one UsageSetAndReporter list holds all three: their tag info is any (Dart's Object)
    ('deprecated_member_use_verifier.go', r'Element(UsageReporter|UsageSet)\[(?:string|Rec_)\]', r'Element\1[any]'),
    ('deprecated_member_use_verifier.go', r'tagInfo (?:string|Rec_), isInSamePackage', 'tagInfo any, isInSamePackage'),
    ('deprecated_member_use_verifier.go', r'\) GetTagInfo\(_ Element, elementMetadata Metadata\) \*(?:string|Rec_) \{', ') GetTagInfo(_ Element, elementMetadata Metadata) any {'),
    ('deprecated_member_use_verifier.go', r'return func\(\) \*Rec_ \{', 'return func() any {'),
    # one UsageSetAndReporter list holds all three: their tag info is any (Dart's Object)
    ('experimental_member_use_verifier.go', r'Element(UsageReporter|UsageSet)\[(?:string|Rec_)\]', r'Element\1[any]'),
    ('experimental_member_use_verifier.go', r'tagInfo (?:string|Rec_), isInSamePackage', 'tagInfo any, isInSamePackage'),
    ('experimental_member_use_verifier.go', r'\) GetTagInfo\(_ Element, elementMetadata Metadata\) \*(?:string|Rec_) \{', ') GetTagInfo(_ Element, elementMetadata Metadata) any {'),
    ('experimental_member_use_verifier.go', r'return func\(\) \*Rec_ \{', 'return func() any {'),
    # one UsageSetAndReporter list holds all three: their tag info is any (Dart's Object)
    ('do_not_submit_member_use_verifier.go', r'Element(UsageReporter|UsageSet)\[(?:string|Rec_)\]', r'Element\1[any]'),
    ('do_not_submit_member_use_verifier.go', r'tagInfo (?:string|Rec_), isInSamePackage', 'tagInfo any, isInSamePackage'),
    ('do_not_submit_member_use_verifier.go', r'\) GetTagInfo\(_ Element, elementMetadata Metadata\) \*(?:string|Rec_) \{', ') GetTagInfo(_ Element, elementMetadata Metadata) any {'),
    ('do_not_submit_member_use_verifier.go', r'return func\(\) \*Rec_ \{', 'return func() any {'),
    ('deprecated_member_use_verifier.go', r'NormalizeDeprecationMessage\(tagInfo\)', 'NormalizeDeprecationMessage(*tagInfo.(*string))'),
]

# (regex, replacement) over every file
REGEX_FIXES = [
    (r'rtAsNil\[(\w+)\]\(([\w.]+)\.ThisOrAncestorOfType\(\)\)', r'ast.ThisOrAncestorOfType[\1](\2)'),
    # rtPtrEq(p *T, v T) with the operands swapped (a switch on a String?)
    (r'rtPtrEq\(("[^"]*"), (\w+)\)', r'rtPtrEq(\2, \1)'),
    # super.visitX(node as XImpl) of a RecursiveAstVisitor
    (r'(?m)^(\t+)nil\((\w+)\.\(\w+\)\)$', r'\1\2.VisitChildren(this.self)'),
]


def ensure_import(s, path):
    line = '\t"%s"\n' % path
    if line in s:
        return s
    return s.replace('import (\n', 'import (\n' + line, 1)


def main():
    bad = 0
    for f, old, new in FIXES:
        p = os.path.join(ROOT, f)
        s = open(p).read()
        if s.count(old) != 1:
            print('fixups: %s: %d matches for %r' % (f, s.count(old), old[:60]), file=sys.stderr)
            bad += 1
            continue
        s = s.replace(old, new)
        for pkg, path in (('ast.', 'github.com/codenameakshay/dartgo/internal/ast'), ('strconv.', 'strconv'), ('strings.', 'strings')):
            if pkg in new:
                s = ensure_import(s, path)
        open(p, 'w').write(s)
    for f, m in DROP:
        p = os.path.join(ROOT, f)
        s = open(p).read()
        s = re.sub(r'^\t' + m + r'\(.*\n', '', s, count=1, flags=re.M)
        s, n = re.subn(r'^func \(this \*\w+\) ' + m + r'\(.*?\n}\n\n?', '', s, count=1, flags=re.M | re.S)
        if n != 1:
            print('fixups: %s: no method %s' % (f, m), file=sys.stderr)
            bad += 1
        open(p, 'w').write(s)
    for f, rx, rep in FILE_REGEX:
        p = os.path.join(ROOT, f)
        s = open(p).read()
        s = re.sub(rx, rep, s)
        if 'diagnostic.' in rep:
            s = ensure_import(s, 'github.com/codenameakshay/dartgo/internal/diagnostic')
        open(p, 'w').write(s)
    for name in sorted(os.listdir(ROOT)):
        if not name.endswith('.go') or name.endswith('_hand.go'):
            continue
        p = os.path.join(ROOT, name)
        s = open(p).read()
        n = s
        for rx, rep in REGEX_FIXES:
            n = re.sub(rx, rep, n)
        if n != s:
            n = ensure_import(n, 'github.com/codenameakshay/dartgo/internal/ast')
            open(p, 'w').write(n)
    return 1 if bad else 0


if __name__ == '__main__':
    sys.exit(main())
