#!/usr/bin/env python3
"""Second postgen pass: mechanical fixes driven by compiler errors. Run after postgen.py; repeats until stable.

- x.(T) where x already has a concrete type (internal/ast getters return the node type)
- x() where x is a field (scanner.Token.Type, ast.SwitchStatementCaseGroup.Members)
"""
import os
import re
import subprocess
import sys

ROOT = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.join(ROOT, '..', '..')
ENV = dict(os.environ, PATH='/opt/homebrew/bin:' + os.environ['PATH'])


def build():
    p = subprocess.run(['go', 'build', '-gcflags=-e', './internal/tosource'], cwd=REPO, capture_output=True, text=True, env=ENV)
    return p.stdout + p.stderr


def skip_assert(rest):
    # length of a leading .(T) in rest, T possibly generic
    if not rest.startswith('.('):
        return 0
    depth = 0
    for i, ch in enumerate(rest[1:], 1):
        if ch in '([':
            depth += 1
        elif ch in ')]':
            depth -= 1
            if depth == 0:
                return i + 1
    return 0


def fix_line(line, col, rule, x, typ=None):
    i = col - 1
    if rule == 'novalue':
        i = line.find(x)
        if i < 0:
            return None
    if line[i:i + len(x)] != x:
        return None
    rest = line[i + len(x):]
    if rule == 'assert':
        n = skip_assert(rest)
        if not n:
            return None
        return line[:i + len(x)] + rest[n:]
    if rule == 'slice':
        return line[:i + len(x)] + '.Slice()' + rest
    if rule == 'novalue':
        # `return f()` of a void f in a void function
        if not line[:i].strip() == 'return':
            return None
        indent = re.match(r'\s*', line).group(0)
        return indent + x + rest + '\n' + indent + 'return'
    if rule == 'downcast':
        if rest.startswith('.('):
            return None
        if not re.match(r'^[\w.()\[\]*]+$', x) or x.endswith(')') and not x.endswith('()'):
            x2 = '(' + x + ')'
            return line[:i] + x2 + '.(' + typ + ')' + rest
        return line[:i + len(x)] + '.(' + typ + ')' + rest
    if rule == 'diagcode':
        # a diagnostic code named like a class (diag.invalidConstant)
        return line[:i] + 'Diag' + x[1:] + rest
    if rule == 'field':
        if not rest.startswith('()'):
            return None
        return line[:i + len(x)] + rest[2:]
    return None


NL = r'\((?:variable|value) of (?:pointer )?type [^)]*NodeList[^)]*\)'
DOWN = {'model.TypeImpl': 'TypeImpl', 'model.FunctionTypeImpl': 'FunctionTypeImpl', 'flow.SharedType': 'TypeImpl',
        'model.InterfaceTypeImpl': 'InterfaceTypeImpl'}
DOWN_RE = re.compile(r'cannot use (.+) \((?:variable|value) of interface type model\.(?:DartType|FunctionType|InterfaceType|TypeImpl)\) as (model\.\w+|flow\.SharedType) value')
RULES = [
    (re.compile(r'(CInvalidConstant) \(type\) is not an expression$'), 'diagcode'),
    (re.compile(r'(.+) \(no value\) used as value$'), 'novalue'),
    (re.compile(r'cannot range over (.+) ' + NL + '$'), 'slice'),
    (re.compile(r'invalid argument: (.+) ' + NL + ' for built-in len'), 'slice'),
    (re.compile(r'cannot use (.+) ' + NL + r' as \[\]'), 'slice'),
    (re.compile(r'invalid operation: cannot index (.+) ' + NL), 'slice'),
    (re.compile(r'in call to \w+, type \*ast\.NodeList\[[^ ]*\] of (.+) does not match \[\]'), 'slice'),
    (re.compile(r'invalid operation: (.+) \((?:variable|value)(?: of)?(?: pointer| struct)? type [^)]*\) is not an interface'), 'assert'),
    (re.compile(r'invalid operation: cannot call (.+) \((?:variable|value) (?:of )?(?:type|pointer type|struct type) [^)]*\): .* is not a function'), 'field'),
]


ONLY = set(sys.argv[1:])


def main():
    for _ in range(10):
        out = build()
        edits = {}
        for ln in out.splitlines():
            m = re.match(r'(?:internal/tosource/)?([A-Za-z_]+\.go):(\d+):(\d+): (.*)', ln)
            if not m:
                continue
            f, l, c, msg = m.group(1), int(m.group(2)), int(m.group(3)), m.group(4)
            if ONLY and f not in ONLY:
                continue
            md = DOWN_RE.match(msg)
            if md and md.group(2) in DOWN:
                edits.setdefault(f, []).append((l, c, 'downcast', md.group(1), DOWN[md.group(2)]))
                continue
            for rx, rule in RULES:
                mm = rx.match(msg)
                if mm:
                    edits.setdefault(f, []).append((l, c, rule, mm.group(1), None))
                    break
        n = 0
        for f, es in edits.items():
            path = os.path.join(ROOT, f)
            lines = open(path).read().split('\n')
            done = set()
            for l, c, rule, x, typ in sorted(set(es), key=lambda e: (-e[0], -e[1])):
                if (l, c) in done:
                    continue
                new = fix_line(lines[l - 1], c, rule, x, typ)
                if new is not None:
                    lines[l - 1] = new
                    n += 1
                    done.add((l, c))
            open(path, 'w').write('\n'.join(lines))
        print('applied', n)
        if n == 0:
            break


if __name__ == '__main__':
    main()
