#!/usr/bin/env python3
"""Copy tool/portgen output (out/portgen/verify/*.go.txt) into internal/verify.

Usage: python3 internal/verify/postgen.py   (from the repo root, after tool/portgen/regen.sh verify)
The systematic part of the port, following internal/resolve/postgen.py: imports, the
syntax names that clash with the model's stand-ins, super calls of the recursive
visitors. ast_alias.go is internal/resolve's with the package renamed. The committed
files carry hand fixes on top (fixups.py, *_hand.go).
"""
import os
import re
import sys

ROOT = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.join(ROOT, '..', '..')
OUT = os.path.join(REPO, 'out', 'portgen', 'verify')
sys.path.insert(0, os.path.join(REPO, 'internal', 'resolve'))
sys.dont_write_bytecode = True
import postgen as rp  # noqa: E402

IMPORTS = '''\t"github.com/codenameakshay/dartgo/internal/ast"
\t. "github.com/codenameakshay/dartgo/internal/flow"
\t. "github.com/codenameakshay/dartgo/internal/model"
\t"github.com/codenameakshay/dartgo/internal/scanner"
'''

TAG = ''

# Files kept by hand instead of the translation.
HAND = {'doc_comment_verifier', 'todo_finder', 'unicode_text_verifier'}


# The runtime's tables are the model's (model/ordered_hand.go, verify_hash_hand.go), so
# values cross between the model and the verifiers; their methods come with them.
SHARED = {'rtOrderedMap': 'type rtOrderedMap[K comparable, V any] = OrderedMap[K, V]',
          'rtOrderedSet': 'type rtOrderedSet[K comparable] = OrderedSet[K]',
          'rtEntry': 'type rtEntry[K comparable, V any] = OrderedEntry[K, V]',
          'rtHashMap': 'type rtHashMap[K rtHashable, V any] = HashMap[K, V]'}


def share_runtime(s):
    out, decls = [], re.split(r'(?m)^(?=func |type |var |const |// )', s)
    for d in decls:
        m = re.match(r'type (\w+)\[', d)
        if m and m.group(1) in SHARED:
            out.append(SHARED[m.group(1)] + '\n\n')
            continue
        m = re.match(r'func \(\w+ \*(\w+)\[', d)
        if m and m.group(1) in SHARED:
            continue
        out.append(d)
    s = ''.join(out).replace('rtEntry[K, V]{k, v}', 'rtEntry[K, V]{Key: k, Value: v}')
    # an AST node's toString is its source
    s = s.replace('func rtStr(v any) string {\n\tswitch x := v.(type) {\n', 'func rtStr(v any) string {\n\tswitch x := v.(type) {\n\tcase ast.Node:\n\t\tif isNilNode(x) {\n\t\t\treturn "null"\n\t\t}\n\t\treturn tosource.ToSource(x)\n', 1)
    return s.replace('import (\n', 'import (\n\t"github.com/codenameakshay/dartgo/internal/ast"\n\t. "github.com/codenameakshay/dartgo/internal/model"\n\t"github.com/codenameakshay/dartgo/internal/tosource"\n', 1)


def exported(pkg):
    names = set()
    for f in os.listdir(os.path.join(REPO, 'internal', pkg)):
        if f.endswith('.go') and not f.endswith('_test.go'):
            src = open(os.path.join(REPO, 'internal', pkg, f)).read()
            names |= set(re.findall(r'^(?:type|func|var|const) ([A-Z]\w*)', src, re.M))
            names |= set(re.findall(r'^\t([A-Z]\w*)\b.*=', src, re.M))
    return names


FLOW_NAMES = exported('flow')


def convert(s):
    s = s.replace('package verify\n', 'package resolve\n', 1)
    s = rp.convert(s).replace('package resolve\n', 'package verify\n', 1)
    s = s.replace(rp.IMPORTS, IMPORTS)
    head, sep, body = s.partition('\n)\n')
    body = body.replace('this.self.droppedDiagnostic', 'droppedDiagnostic')
    # syntax names the model also declares (besides internal/resolve's list)
    body = re.sub(r'(?<![.\w])(Combinator)(?![\w(])', r'AST\1', body)
    # internal/diagnostic types withArguments parameters string, int or any
    body = re.sub(r'DiagnosticWithArguments\[func\(([^()]*)\) LocatableDiagnostic\]',
                  lambda m: 'DiagnosticWithArguments[func(%s) LocatableDiagnostic]' % ', '.join(
                      t if t in ('string', 'int') else 'any' for t in [x.strip() for x in m.group(1).split(',') if x.strip()]), body)
    head += '\n'
    for pkg in ('ast', 'scanner'):
        if not re.search(r'(?<![\w.])' + pkg + r'\.', body):
            head = head.replace('\t"github.com/codenameakshay/dartgo/internal/%s"\n' % pkg, '')
    if not FLOW_NAMES.intersection(re.findall(r'(?<![\w.])([A-Z]\w*)', body)):
        head = head.replace('\t. "github.com/codenameakshay/dartgo/internal/flow"\n', '')
    return head[:-1] + sep + body


def main():
    for name in sorted(os.listdir(OUT)):
        if not name.endswith('.go.txt'):
            continue
        base = name[:-len('.go.txt')]
        if base in HAND:
            continue
        with open(os.path.join(OUT, name)) as f:
            s = f.read()
        if base == 'portrt':
            base = 'portrt_gen'
            s = share_runtime(s)
        elif base == 'records_gen':
            have = set()
            for dep in ('model',):
                with open(os.path.join(REPO, 'internal', dep, 'records_gen.go')) as f:
                    have |= set(re.findall(r'^type (\w+)', f.read(), re.M))
            s = re.sub(r'^type (\w+) struct \{\n(?:\t.*\n)*\}\n', lambda m: '' if m.group(1) in have else m.group(0), s, flags=re.M)
            s = convert(s)
        else:
            s = convert(s)
        with open(os.path.join(ROOT, base + '.go'), 'w') as f:
            f.write(TAG + s)
    with open(os.path.join(REPO, 'internal', 'resolve', 'ast_alias.go')) as f:
        s = f.read().replace('package resolve\n', '// Code generated by internal/verify/postgen.py from internal/resolve/ast_alias.go; DO NOT EDIT.\n\npackage verify\n', 1)
    with open(os.path.join(ROOT, 'ast_alias.go'), 'w') as f:
        f.write(TAG + s)


if __name__ == '__main__':
    sys.exit(main())
