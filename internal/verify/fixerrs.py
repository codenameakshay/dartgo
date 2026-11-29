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
    p = subprocess.run(['go', 'build', '-gcflags=-e', './internal/verify'], cwd=REPO, capture_output=True, text=True, env=ENV)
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
    if rule == 'convfrom':
        j = line.rfind(x, 0, i + 1)
        if j < 0:
            j = line.find(x)
        if j < 0:
            return None
        return line[:j] + typ + line[j + len(x):]
    if rule == 'objfunc':
        recv, m = x.rsplit('.', 1)
        j = line.find(x + '()')
        if j < 0:
            return None
        return line[:j] + 'dartObject' + m + '(' + recv + ')' + line[j + len(x) + 2:]
    if rule == 'nodefunc':
        # x.M(args) -> nodeM(x, args): a member of the analyzer's AST that hand_node.go supplies
        recv, m = x.rsplit('.', 1)
        j = line.find(x + '(')
        if j < 0:
            return None
        rest = line[j + len(x) + 1:]
        return line[:j] + 'node' + m + '(' + recv + ('' if rest.startswith(')') else ', ') + rest
    if rule == 'display':
        # getDisplayString({withNullability = true}) is (preferTypeAlias, withNullability) in the model
        j = line.rfind('GetDisplayString(', 0, i + 1)
        if j < 0:
            j = line.find('GetDisplayString(', i)
        if j < 0:
            return None
        k = j + len('GetDisplayString(')
        if line[k] == ')':
            return line[:k] + 'false, true' + line[k:]
        if line[k:].startswith('false, ') or line[k:].startswith('true, '):
            return None
        return line[:k] + 'false, ' + line[k:]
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
    if rule == 'containsp':
        j = line.rfind('rtContains(', 0, i)
        if j < 0:
            return None
        return line[:j] + 'rtContainsP(' + line[j + len('rtContains('):]
    if rule == 'ptr':
        return line[:i] + 'rtPtr(' + x + ')' + rest
    if rule == 'deref':
        return line[:i] + '(*' + x + ')' + rest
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
    (re.compile(r'(.+) \(no value\) used as value$'), 'novalue'),
    (re.compile(r'cannot range over (.+) ' + NL + '$'), 'slice'),
    (re.compile(r'invalid argument: (.+) ' + NL + ' for built-in len'), 'slice'),
    (re.compile(r'cannot use (.+) ' + NL + r' as \[\]'), 'slice'),
    (re.compile(r'invalid operation: cannot index (.+) ' + NL), 'slice'),
    (re.compile(r'in call to \w+, type \*ast\.NodeList\[[^ ]*\] of (.+) does not match \[\]'), 'slice'),
    (re.compile(r'in call to \w+, type NodeList(?:Impl)?\[[^ ]*\] of (.+) does not match \[\]'), 'slice'),
    (re.compile(r'not enough arguments in call to (.+)\.GetDisplayString$'), 'display'),
    (re.compile(r'cannot use (.+) \((?:variable|value) of type \*string\) as string value'), 'deref'),
    (re.compile(r'in call to rtContains, type \*(?:int|string) of (.+) does not match inferred type \w+ for T'), 'containsp'),
    (re.compile(r'in call to \w+, type \*int of (.+) does not match inferred type int for T'), 'deref'),
    (re.compile(r'cannot use (\w+) \(variable of type \*(?:model\.)?(\w+)\) as (?:model\.)?\2 value'), 'deref'),
    (re.compile(r'cannot use (\w+) \(variable of type \*(?:model\.)?DiagnosticMessage(?:Impl)?\) as (?:model\.)?DiagnosticMessage(?:Impl)? value'), 'deref'),
    (re.compile(r'cannot use (\w+) \(variable of type \*DiagnosticMessageImpl\) as (?:model\.)?DiagnosticMessage value'), 'deref'),
    (re.compile(r'cannot use (.+) \(value of struct type (\w+)\) as \*\2 value in return statement'), 'ptr'),
    (re.compile(r'in call to \w+, type \*string of (.+) does not match inferred type string for T'), 'deref'),
    (re.compile(r'invalid operation: (.+) \((?:variable|value)(?: of)?(?: pointer| struct)? type [^)]*\) is not an interface'), 'assert'),
    (re.compile(r'invalid operation: cannot call (.+) \((?:variable|value) (?:of )?(?:type|pointer type|struct type) [^)]*\): .* is not a function'), 'field'),
]


ONLY = set(sys.argv[1:])
DARTOBJ_FUNCS = set(re.findall(r'^func dartObject(\w+)\(', open(os.path.join(ROOT, 'dart_object_hand.go')).read(), re.M))
NODE_FUNCS = set(re.findall(r'^func node(\w+)\(', open(os.path.join(ROOT, 'hand_node.go')).read(), re.M))


def main():
    for _ in range(10):
        out = build()
        edits = {}
        for ln in out.splitlines():
            # rtConvSlice[To, From](x) with From not x's element type: take x's
            mc = re.match(r'(?:internal/verify/)?([A-Za-z_]+\.go):(\d+):(\d+): cannot use .* \(value of type \[\](?:model\.)?(\w+)\) as \[\](?:model\.)?(\w+) value in argument to (rtConvSlice|rtCheckSlice)\[(\w+), (\w+)\]$', ln)
            if mc:
                edits.setdefault(mc.group(1), []).append((int(mc.group(2)), int(mc.group(3)), 'convfrom', '%s[%s, %s](' % (mc.group(6), mc.group(7), mc.group(8)), '%s[%s, %s](' % (mc.group(6), mc.group(7), mc.group(4))))
                continue
            # rtConvSlice[A, B](x) used as []B: the arguments are swapped
            mc = re.match(r'(?:internal/verify/)?([A-Za-z_]+\.go):(\d+):(\d+): cannot use (rtConvSlice)\[(\w+), (\w+)\]\(.* \(value of type \[\](?:model\.)?\w+\) as \[\](?:model\.)?(\w+) value', ln)
            if mc and mc.group(6) == mc.group(7):
                edits.setdefault(mc.group(1), []).append((int(mc.group(2)), int(mc.group(3)), 'convfrom', 'rtConvSlice[%s, %s](' % (mc.group(5), mc.group(6)), 'rtConvSlice[%s, %s](' % (mc.group(6), mc.group(5))))
                continue
            mn = re.match(r'(?:internal/verify/)?([A-Za-z_]+\.go):(\d+):(\d+): (\S+) undefined \(type .* has no field or method (\w+)\)$', ln)
            if mn and 'model.DartObject has no field' in ln and mn.group(5) in DARTOBJ_FUNCS and mn.group(4).endswith('.' + mn.group(5)):
                edits.setdefault(mn.group(1), []).append((int(mn.group(2)), int(mn.group(3)), 'objfunc', mn.group(4), None))
                continue
            if mn and mn.group(5) in NODE_FUNCS and mn.group(4).endswith('.' + mn.group(5)):
                edits.setdefault(mn.group(1), []).append((int(mn.group(2)), int(mn.group(3)), 'nodefunc', mn.group(4), None))
                continue
            m = re.match(r'(?:internal/verify/)?([A-Za-z_]+\.go):(\d+):(\d+): (.*)', ln)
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
            text = open(path).read()
            closures = sorted({(l, c) for l, c, rule, x, _ in es if rule == 'slice' and x.startswith('func()') and '{…}' in x}, reverse=True)
            if closures:
                starts = [0]
                for ln_ in text.split('\n'):
                    starts.append(starts[-1] + len(ln_) + 1)
                for l, c in closures:
                    a = starts[l - 1] + c - 1
                    if not text.startswith('func()', a):
                        continue
                    depth, j = 0, text.index('{', a)
                    while True:
                        depth += {'{': 1, '}': -1}.get(text[j], 0)
                        if depth == 0:
                            break
                        j += 1
                    if text.startswith('()', j + 1):
                        text = text[:a] + 'nodeSlice(' + text[a:j + 3] + ')' + text[j + 3:]
                        n += 1
                es = [e for e in es if (e[0], e[1]) not in closures]
            lines = text.split('\n')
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
