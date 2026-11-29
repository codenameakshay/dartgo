#!/usr/bin/env python3
"""Copy tool/portgen output (out/portgen/resolve/*.go.txt) into internal/resolve.

Usage: python3 internal/resolve/postgen.py [unit]   (from the repo root, after tool/portgen/regen.sh resolve)
With unit resolveverify (the error verifiers the resolver drives), only that unit's
files are copied.
The rules here are the systematic part of the port: imports, names that clash with
the model's syntax stand-ins, super calls of the recursive visitors and the default
context type of the resolver's visit methods. The committed files carry hand fixes
on top; `git diff <import commit> -- internal/resolve` shows them.
"""
import os
import re
import sys

ROOT = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(ROOT, '..', '..', 'out', 'portgen', 'resolve')

IMPORTS = '''\t"github.com/codenameakshay/dartgo/internal/ast"
\t. "github.com/codenameakshay/dartgo/internal/flow"
\t. "github.com/codenameakshay/dartgo/internal/model"
\t"github.com/codenameakshay/dartgo/internal/scanner"
\t"github.com/codenameakshay/dartgo/internal/typeinfer"
'''

# Analyzer syntax names that internal/model also declares as small stand-ins; the
# resolver means the internal/ast node (see ast_alias.go).
AST_CLASH = ['AstNode', 'AstNodeImpl', 'Expression', 'ExpressionImpl', 'ConstructorInitializer',
             'Annotation', 'AnnotationImpl', 'SimpleIdentifier', 'SimpleIdentifierImpl',
             'PrefixedIdentifier', 'ImportPrefixReference', 'NamedType', 'DeclaredVariablePatternImpl',
             'Token', 'TokenType', 'Keyword']
CLASH_RE = re.compile(r'(?<![.\w])(' + '|'.join(AST_CLASH) + r')(?![\w(:])')


# Methods of the analyzer's AST classes that need the resolver; they are
# functions here (hand_node.go) taking the node first.
NODE_METHODS = {'RecordStaticType': 'recordStaticType', 'SetPseudoExpressionStaticType': 'setPseudoExpressionStaticType',
                'ReplaceWith': 'replaceWith', 'ResolveElement': 'resolveElement', 'ResolveExpression': 'resolveExpression',
                'VisitChildrenWithHooks': 'visitChildrenWithHooks'}
NODE_METHOD_RE = re.compile(r'\.(' + '|'.join(NODE_METHODS) + r')\(')


def receiver_start(s, end):
    # start of the postfix expression that ends at s[end] (exclusive)
    i = end
    while i > 0:
        c = s[i - 1]
        if c in ')]':
            depth, j = 0, i - 1
            while j >= 0:
                if s[j] in ')]':
                    depth += 1
                elif s[j] in '([':
                    depth -= 1
                    if depth == 0:
                        break
                j -= 1
            i = j
        elif c.isalnum() or c in '_.':
            i -= 1
        else:
            break
    return i


def node_methods(body):
    out, pos = [], 0
    for m in NODE_METHOD_RE.finditer(body):
        start = receiver_start(body, m.start())
        recv = body[start:m.start()]
        if start < pos or recv.startswith('this.'):
            continue
        sep = '' if body[m.end()] == ')' else ', '
        out.append(body[pos:start] + NODE_METHODS[m.group(1)] + '(' + recv + sep)
        pos = m.end()
    out.append(body[pos:])
    return ''.join(out)


def convert(s):
    if 'import (' in s:
        s = s.replace('import (\n', 'import (\n' + IMPORTS, 1)
    else:
        s = s.replace('package resolve\n', 'package resolve\n\nimport (\n' + IMPORTS + ')\n', 1)
    head, sep, body = s.partition('\n)\n')
    body = CLASH_RE.sub(r'AST\1', body)
    # a type switch case or the last type of a case list ends in ':' too
    body = re.sub(r'(\bcase [^\n:]*?)(?<![.\w])(' + '|'.join(AST_CLASH) + r'):', r'\1AST\2:', body)
    # the visitor base classes are marker interfaces (hand.go)
    body = re.sub(r'\b(AstVisitor|RecursiveAstVisitor|GeneralizingAstVisitor|ThrowingAstVisitor|SimpleAstVisitor)\[[^\]]*\]', r'\1', body)
    body = node_methods(body)
    # diag.x.at(node) where the translator lost the code
    body = re.sub(r'\bthis\.self\.(At|AtOffset)\(', r'droppedDiagnostic.\1(', body)
    # inferenceLogWriter is always null: logging is for the analyzer's own debugging
    body = re.sub(r'^func\(\) \{ if (_t\d+) := InferenceLogWriter\(\); \1 != nil \{ .* \} \}\(\)\n', '', body, flags=re.M)
    # super.visitX(node) of a RecursiveAstVisitor
    body = re.sub(r'^nil\((\w+)\)$', r'\1.VisitChildren(this.self)', body, flags=re.M)
    # visitX(node, {contextType = UnknownInferredType.instance})
    body = re.sub(r'^(func \(this \*\w+\) Visit\w+\(node \w+, contextType TypeImpl\) \{\n)',
                  r'\1if contextType == nil {\ncontextType = UnknownInferredType_instance\n}\n', body, flags=re.M)
    return head + sep + body




def main():
    out = OUT
    if len(sys.argv) > 1:
        out = os.path.join(ROOT, '..', '..', 'out', 'portgen', sys.argv[1])
    for name in sorted(os.listdir(out)):
        if out != OUT and name == 'portrt.go.txt':
            continue
        if not name.endswith('.go.txt'):
            continue
        base = name[:-len('.go.txt')]
        if base == 'portrt':
            base = 'portrt_gen'
        with open(os.path.join(out, name)) as f:
            s = f.read()
        if base == 'scope_context':
            # internal/link carries the hand-fixed port of scope_context.dart
            with open(os.path.join(ROOT, '..', 'link', 'scope_context.go')) as f:
                s = f.read().replace('package link\n', 'package resolve\n', 1)
        elif base == 'records_gen':
            have = set()
            for dep in ('model', 'flow'):
                with open(os.path.join(ROOT, '..', dep, 'records_gen.go')) as f:
                    have |= set(re.findall(r'^type (\w+)', f.read(), re.M))
            s = re.sub(r'^type (\w+) struct \{\n(?:\t.*\n)*\}\n', lambda m: '' if m.group(1) in have else m.group(0), s, flags=re.M)
            s = convert(s)
        elif base != 'portrt_gen':
            s = convert(s)
        with open(os.path.join(ROOT, base + '.go'), 'w') as f:
            f.write(s)


if __name__ == '__main__':
    sys.exit(main())
