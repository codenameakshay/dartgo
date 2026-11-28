#!/usr/bin/env python3
"""Second postgen pass: apply mechanical fixes driven by compiler errors (a Dart upcast Statement to Node, map reads
the translator turned into pointer reads, and calls used as values). Run after postgen.py; repeats until stable."""
import re, subprocess, os, sys

ROOT = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.join(ROOT, '..', '..')

def build():
    p = subprocess.run(['go', 'test', '-c', '-gcflags=-e', '-o', '/dev/null', './internal/flow'], cwd=REPO, capture_output=True, text=True,
                       env=dict(os.environ, PATH='/opt/homebrew/bin:' + os.environ['PATH']))
    return p.stdout + p.stderr

def split_args(s):
    depth, cur, out = 0, '', []
    for ch in s:
        if ch in '([{': depth += 1
        if ch in ')]}': depth -= 1
        if ch == ',' and depth == 0:
            out.append(cur.strip()); cur = ''
        else:
            cur += ch
    out.append(cur.strip())
    return out

def fix_line(line, col, rule, x):
    i = col - 1
    if rule == 'node':
        if line[i:i + len(x)] != x: return None
        return line[:i] + 'asNode[Node](' + x + ')' + line[i + len(x):]
    if rule == 'getptr':
        if line[i:i + len(x)] != x: return None
        a = split_args(x[len('rtGetPtr('):-1])
        return line[:i] + a[0] + '[' + a[1] + ']' + line[i + len(x):]
    if rule == 'unused':
        if line.rstrip().endswith('{') or line.rstrip().endswith('('): return None
        return line + '\n' + re.match(r'\s*', line).group(0) + '_ = ' + x
    if rule == 'novalue':
        if line[i:i + len(x)] != x: return None
        m = re.match(r'\.\(\w+\)', line[i + len(x):])
        if not m: return None
        return line[:i + len(x)] + line[i + len(x) + m.end():]
    return None

RULES = [
    (re.compile(r'cannot use (.+) \((?:variable|value|map index expression)(?: of(?: interface)? type| of struct type| of interface type) [^)]*\) as Node value'), 'node'),
    (re.compile(r'cannot use (rtGetPtr\(.*\)) \(value of type \*'), 'getptr'),
    (re.compile(r'(.+) \(no value\) used as value'), 'novalue'),
    (re.compile(r'declared and not used: (\w+)'), 'unused'),
]

def main():
    for _ in range(8):
        out = build()
        edits = {}
        for ln in out.splitlines():
            m = re.match(r'(?:internal/flow/)?([A-Za-z_]+\.go):(\d+):(\d+): (.*)', ln)
            if not m: continue
            f, l, c, msg = m.group(1), int(m.group(2)), int(m.group(3)), m.group(4)
            for rx, rule in RULES:
                mm = rx.match(msg)
                if mm:
                    edits.setdefault(f, []).append((l, c, rule, mm.group(1)))
                    break
        n = 0
        for f, es in edits.items():
            path = os.path.join(ROOT, f)
            lines = open(path).read().split('\n')
            done = set()
            for l, c, rule, x in sorted(set(es), key=lambda e: (-e[0], -e[1])):
                if (l, c) in done: continue
                new = fix_line(lines[l - 1], c, rule, x)
                if new is not None:
                    lines[l - 1] = new; n += 1; done.add((l, c))
            open(path, 'w').write('\n'.join(lines))
        if edits: subprocess.run(['gofmt', '-w'] + [os.path.join(ROOT, f) for f in edits], env=dict(os.environ, PATH='/opt/homebrew/bin:' + os.environ['PATH']))
        print('applied', n)
        if n == 0: break

def vet_unreachable():
    env = dict(os.environ, PATH='/opt/homebrew/bin:' + os.environ['PATH'])
    for _ in range(6):
        p = subprocess.run(['go', 'vet', './internal/flow'], cwd=REPO, capture_output=True, text=True, env=env)
        hits = re.findall(r'(?:internal/flow/)?([A-Za-z_]+\.go):(\d+):\d+: unreachable code', p.stdout + p.stderr)
        if not hits: break
        by = {}
        for f, l in hits: by.setdefault(f, []).append(int(l))
        for f, ls in by.items():
            path = os.path.join(ROOT, f)
            lines = open(path).read().split('\n')
            for l in sorted(set(ls), reverse=True): del lines[l - 1]
            open(path, 'w').write('\n'.join(lines))

if __name__ == '__main__':
    main()
    vet_unreachable()
