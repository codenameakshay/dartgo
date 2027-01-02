#!/usr/bin/env python3
"""Compare dartgo with the real analyzer of an older Dart SDK, fixture by fixture.

usage: tool/older-sdk/sweep.py <command> <dart tag> [regex on suite/fixture]
  prep    copy the fixtures of this repo and of the SDK's own tests, without experiments
  oracle  run the SDK's analyzer on each (only on fixtures that have no result yet)
  run     run dartgo on each and print the differences by diagnostic
  all     prep, oracle and run
  errors  print the compile-time errors for internal/diagnostic/older_errors.go, from the
          last full runs of all the tags given, separated by commas

tool/older-sdk/setup.sh prepares a tag. Environment: DARTGO (the binary, default out/dartgo),
JOBS (default 2), TOP (groups printed, default 40).
"""
import collections, json, os, re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SUITES = ['diagnostics', 'linter-rules', 'resolution']
JOBS = int(os.environ.get('JOBS', '2'))
# Codes that differ only in their internal name.
SAME = [('multiple_combinators_deprecated', 'multiple_combinators'), ('undefined_method_on_type_literal', 'undefined_method')]

# Common errors to trust although a rare fixture differs: `c?.m<int>.call(0)` has a second error
# before Dart 3.14, and an ambiguous extension member orders its names differently in Dart 3.11.
TRUSTED = {'unchecked_property_access_of_nullable_value', 'non_type_as_type_argument'}


class Sweep:
    def __init__(self, tag, pattern=''):
        self.tag, self.pattern = tag, pattern
        self.work = f'{REPO}/out/older-sdk/{tag}'
        self.sdk = open(self.work + '/sdk').read().strip()
        self.language = tuple(int(n) for n in tag.split('.')[:2])

    def files(self, fixture):
        """The fixture's files for this SDK: its language version at most, and no experiments."""
        def version(m):
            return m[0] if (int(m[1]), int(m[2])) <= self.language else '"languageVersion":"%d.%d"' % self.language
        out = {}
        for base, _, names in os.walk(fixture):
            for name in names:
                data = open(f'{base}/{name}', 'rb').read()
                if name == 'package_config.json':
                    data = re.sub(r'"languageVersion":\s*"(\d+)\.(\d+)"', version, data.decode()).encode()
                elif name == 'analysis_options.yaml':
                    text = re.sub(r'^( *)enable-experiment:\n(?:\1 *- .*\n?)+', '', data.decode(), flags=re.M)
                    data = re.sub(r'^analyzer:\n(?! )', '', '' if text.strip() == 'analyzer:' else text, flags=re.M).encode()
                out[os.path.relpath(f'{base}/{name}', fixture)] = data
        return out

    def prep(self):
        shutil.rmtree(self.work + '/fx', ignore_errors=True)
        newest, own = REPO + '/testdata/fixtures', self.work + '/fixtures'
        shutil.copytree(newest + '/_packages', self.work + '/fx/_packages')

        def copy(job):
            root, suffix, suite, name = job
            files = self.files(f'{root}/{suite}/{name}')
            if suffix and os.path.isdir(f'{newest}/{suite}/{name}'):
                other = self.files(f'{newest}/{suite}/{name}')
                files_only = lambda f: {k: v for k, v in f.items() if k != 'fixture.json'}
                if files_only(files) == files_only(other):
                    return 0
            for path, data in files.items():
                path = f'{self.work}/fx/{suite}/{name}{suffix}/{path}'
                os.makedirs(os.path.dirname(path), exist_ok=True)
                open(path, 'wb').write(data)
            return 1
        jobs = [(root, suffix, suite, name) for root, suffix in ((newest, ''), (own, '@old')) for suite in SUITES
                for name in sorted(os.listdir(f'{root}/{suite}'))]
        with ThreadPoolExecutor(JOBS) as pool:
            print(self.tag, sum(pool.map(copy, jobs)), 'fixtures')

    def jobs(self):
        for suite in SUITES:
            for name in sorted(os.listdir(f'{self.work}/fx/{suite}')):
                if self.pattern and not re.search(self.pattern, f'{suite}/{name}'):
                    continue
                path, rule = f'{self.work}/fx/{suite}/{name}', ''
                if suite == 'linter-rules':
                    scope = json.load(open(path + '/fixture.json')).get('diagnostics', {}).get('scope', '')
                    rule = scope[5:] if scope.startswith('rule:') else name.split('__')[0]
                yield path, rule, f'{suite}~{name}'

    def oracle(self):
        want = self.work + '/want'
        os.makedirs(want, exist_ok=True)
        jobs = [j for j in self.jobs() if not os.path.exists(f'{want}/{j[2]}')]

        def batch(todo):
            crashes = 0
            while todo:
                lines = ''.join(f'{path}\t{rule}\t{want}/{key}\n' for path, rule, key in todo)
                subprocess.run([self.work + '/batch'], input=lines, text=True, capture_output=True, env=dict(os.environ, DARTGO_SDK=self.sdk))
                todo = [j for j in todo if not os.path.exists(f'{want}/{j[2]}')]
                if todo:  # the analyzer itself crashes on a few fixtures
                    open(f'{want}/{todo[0][2]}', 'w').write('ORACLE CRASH\n')
                    todo, crashes = todo[1:], crashes + 1
            return crashes
        with ThreadPoolExecutor(JOBS) as pool:
            print(self.tag, sum(pool.map(batch, [jobs[i::JOBS] for i in range(JOBS)])), 'analyzer crashes, not compared')

    def run(self):
        os.makedirs(self.work + '/got', exist_ok=True)
        binary = os.environ.get('DARTGO', REPO + '/out/dartgo')

        def batch(todo):
            lines = ''.join(f'{path}\t{rule}\t{self.work}/got/{key}\n' for path, rule, key in todo)
            subprocess.run([binary, 'diags', 'batch'], input=lines, text=True, check=True, env=dict(os.environ, DARTGO_SDK=self.sdk))

        def compare(job):
            key = job[2]
            got, want = (open(f'{self.work}/{side}/{key}').read() for side in ('got', 'want'))
            for new, old in SAME:
                got, want = got.replace(f'\t{new}\t', f'\t{old}\t'), want.replace(f'\t{new}\t', f'\t{old}\t')
            if got == want or 'ORACLE ' in want:
                return None
            a, b = collections.Counter(want.splitlines()), collections.Counter(got.splitlines())
            code = lambda line: line.split('\t')[3] if line.count('\t') > 2 else line[:60]
            return key, ' '.join(sorted({'-' + code(l) for l in a - b} | {'+' + code(l) for l in b - a})) or 'order'
        jobs = list(self.jobs())
        with ThreadPoolExecutor(JOBS) as pool:
            list(pool.map(batch, [jobs[i::JOBS] for i in range(JOBS)]))
        failed = [r for r in map(compare, jobs) if r]
        open(f'{self.work}/failed{".part" if self.pattern else ""}.tsv', 'w').writelines(f'{k}\t{c}\n' for k, c in failed)
        print(self.tag, len(jobs), 'fixtures,', len(failed), 'differ')
        for group, n in collections.Counter(c for _, c in failed).most_common(int(os.environ.get('TOP', '40'))):
            print(f'{n:5d} {group}')


def errors(tags):
    """The errors to trust. The others cover every fixture that differs and has an error."""
    seen, blamed = collections.Counter(), collections.Counter()
    failing = []
    for tag in tags:
        work = f'{REPO}/out/older-sdk/{tag}'
        failed = {line.split('\t')[0] for line in open(work + '/failed.tsv')}
        for key in os.listdir(work + '/got'):
            if key.startswith('linter-rules'):
                continue
            fields = [line.split('\t') for line in open(f'{work}/got/{key}')]
            codes = {f[3] for f in fields if len(f) > 4 and f[4] == 'ERROR'}
            seen.update(codes)
            if key in failed and codes:
                blamed.update(codes)
                failing.append(codes)
    rejected = set()
    failing = [codes - TRUSTED for codes in failing if codes - TRUSTED]
    for code in sorted(blamed, key=lambda c: (-blamed[c] / seen[c], c)):
        if any(code in codes and not codes & rejected for codes in failing):
            rejected.add(code)
    for code in sorted(seen.keys() - (rejected - TRUSTED)):
        print(f'\t"{code}": true,')


if __name__ == '__main__':
    if len(sys.argv) < 3 or sys.argv[1] not in ('prep', 'oracle', 'run', 'all', 'errors'):
        sys.exit(__doc__)
    if sys.argv[1] == 'errors':
        errors(sys.argv[2].split(','))
    else:
        sweep = Sweep(*sys.argv[2:4])
        for step in ['prep', 'oracle', 'run'] if sys.argv[1] == 'all' else [sys.argv[1]]:
            getattr(sweep, step)()
