#!/usr/bin/env python3
"""Undo Dart's covariant overrides of the shared analyzer's interfaces.

A resolver interface that embeds a generic interface of internal/typeinfer or
internal/flow (TypeAnalyzer[...], TypeAnalyzerErrors[...], VariableBinder[...])
redeclares some of its methods with narrower parameter types, which Dart allows
and Go does not. This drops the redeclarations and gives the implementing
methods the embedded interface's signature, converting each narrowed parameter
back on entry. Run after postgen.py (build.sh gen).
"""
import glob
import os
import re

ROOT = os.path.dirname(os.path.abspath(__file__))
SHARED = [os.path.join(ROOT, '..', d) for d in ('typeinfer', 'flow')]


def split_top(s, sep=','):
    parts, depth, cur = [], 0, ''
    for ch in s:
        if ch in '([{':
            depth += 1
        elif ch in ')]}':
            depth -= 1
        if ch == sep and depth == 0:
            parts.append(cur)
            cur = ''
        else:
            cur += ch
    if cur.strip():
        parts.append(cur)
    return [p.strip() for p in parts]


def parse_interfaces(text):
    out = {}
    for m in re.finditer(r'^type (\w+)(\[[^\n]*?\])? interface \{\n(.*?)^\}', text, re.S | re.M):
        params = [p.split()[0] for p in split_top(m.group(2)[1:-1])] if m.group(2) else []
        embeds, methods = [], {}
        for line in m.group(3).split('\n'):
            line = line.strip()
            mm = re.match(r'^(\w+)\((.*)$', line)
            if mm:
                methods[mm.group(1)] = line
            elif re.match(r'^[\w.]+(\[.*\])?$', line):
                embeds.append(line)
        out[m.group(1)] = (params, embeds, methods)
    return out


def subst(text, mapping):
    if not mapping:
        return text
    return re.sub(r'\b(' + '|'.join(map(re.escape, mapping)) + r')\b', lambda m: mapping[m.group(1)], text)


def instantiate(name, args, shared, seen=None):
    """Methods of shared interface name[args], with embedded interfaces."""
    if name not in shared:
        return {}
    params, embeds, methods = shared[name]
    mapping = dict(zip(params, args))
    res = {}
    for e in embeds:
        en, ea = parse_ref(e)
        res.update(instantiate(en, [subst(a, mapping) for a in ea], shared))
    for k, v in methods.items():
        res[k] = subst(v, mapping)
    return res


def parse_ref(ref):
    m = re.match(r'^([\w.]+)(?:\[(.*)\])?$', ref)
    return m.group(1).split('.')[-1], split_top(m.group(2)) if m.group(2) else []


def sig_parts(line):
    # "Name(params) results" -> (name, [params], results)
    m = re.match(r'^(\w+)\(', line)
    depth, i = 0, m.end() - 1
    for j in range(i, len(line)):
        if line[j] == '(':
            depth += 1
        elif line[j] == ')':
            depth -= 1
            if depth == 0:
                break
    return m.group(1), split_top(line[i + 1:j]), line[j + 1:].strip().rstrip('{').strip()


def param_types(params):
    # Go allows "a, b T"; expand to per-parameter types
    out, pending = [], []
    for p in params:
        bits = p.split(None, 1)
        if len(bits) == 1:
            pending.append(bits[0])
            continue
        for n in pending:
            out.append((n, bits[1]))
        pending = []
        out.append((bits[0], bits[1]))
    return out


def main():
    shared_text = ''
    for d in SHARED:
        for f in sorted(glob.glob(os.path.join(d, '*.go'))):
            if not f.endswith('_test.go'):
                shared_text += open(f).read() + '\n'
    shared = parse_interfaces(shared_text)
    files = {f: open(f).read() for f in sorted(glob.glob(os.path.join(ROOT, '*.go')))}
    local = {}
    for f, t in files.items():
        for name, v in parse_interfaces(t).items():
            local[name] = (f, v)
    for name, (f, (params, embeds, methods)) in local.items():
        inherited = {}
        for e in embeds:
            en, ea = parse_ref(e)
            if en in shared and en not in local:
                inherited.update(instantiate(en, ea, shared))
        dup = [m for m in methods if m in inherited and methods[m] != inherited[m]]
        if not dup:
            continue
        obj = name[0].lower() + name[1:] + 'Obj' if name[0] != '_' else '_' + name[1].lower() + name[2:] + 'Obj'
        t = files[f]
        for m in dup:
            t = t.replace('\t' + methods[m] + '\n', '', 1)
        for g, gt in files.items():
            src = t if g == f else gt
            for m in dup:
                rx = re.compile(r'^func \(this \*' + re.escape(obj) + r'\) (' + m + r'\(.*)\{$', re.M)
                mm = rx.search(src)
                if not mm:
                    continue
                _, old_params, _ = sig_parts(mm.group(1))
                _, new_params, new_res = sig_parts(inherited[m])
                old = param_types(old_params)
                new = param_types(new_params)
                if len(old) != len(new):
                    continue
                ps, conv = [], []
                for (on, ot), (_, nt) in zip(old, new):
                    if ot == nt:
                        ps.append('%s %s' % (on, nt))
                    else:
                        ps.append('%s_ %s' % (on, nt))
                        conv.append('\t%s, _ := any(%s_).(%s)\n' % (on, on, ot))
                head = 'func (this *%s) %s(%s)%s {\n' % (obj, m, ', '.join(ps), ' ' + new_res if new_res else '')
                src = src[:mm.start()] + head + ''.join(conv) + src[mm.end() + 1:]
            if g == f:
                t = src
            else:
                files[g] = src
        files[f] = t
    for f, t in files.items():
        if open(f).read() != t:
            open(f, 'w').write(t)


if __name__ == '__main__':
    main()
