// Checks the build-time HTML. Run with: npm run check
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { esc, fill, inline, projects, safeHref } from '../src/render.ts';
import {
  detectSdkTarget,
  mapGitHubRelease,
  newestFirst,
  parseReleaseHeadline,
  parseReleaseHighlights,
  visibleReleases,
} from './generate-data.mjs';

const read = (p) => fs.readFileSync(new URL(p, import.meta.url), 'utf8');
const data = JSON.parse(read('../src/data/generated.json'));

// Release notes come from GitHub, so markup in them must stay text.
assert.equal(esc('<a "b">&'), '&lt;a &quot;b&quot;&gt;&amp;');
assert.equal(inline('**New** `<x>`'), '<strong>New</strong> <code>&lt;x&gt;</code>');
assert.equal(inline('no--op, --no-pub.'), 'no--op, <span class="flag">--no-pub</span>.');
assert.equal(inline('[a](https://x.dev/)'), '<a href="https://x.dev/">a</a>');
assert.equal(inline('[a](javascript:alert(1))'), '[a](javascript:alert(1))');

// Flags and inline markdown must not corrupt link URLs, code spans, or tag nesting.
assert.equal(inline('`--no-pub`'), '<code>--no-pub</code>');
assert.equal(inline('`a **b** [c](https://x.dev/)`'), '<code>a **b** [c](https://x.dev/)</code>');
assert.equal(
  inline('[docs](https://x.dev/?--no-pub&-v=1#--flag)'),
  '<a href="https://x.dev/?--no-pub&amp;-v=1#--flag">docs</a>',
);
assert.equal(
  inline('[docs](https://x.dev/a**b**c)'),
  '<a href="https://x.dev/a**b**c">docs</a>',
);
assert.equal(inline('**bold `code**`'), '**bold <code>code**</code>');
assert.equal(inline('**bold `--no-pub` flag**'), '<strong>bold <code>--no-pub</code> flag</strong>');
assert.equal(inline('<-foo and a&-bar'), '&lt;-foo and a&amp;-bar');
assert.equal(safeHref('https://github.com/codenameakshay/dartgo'), 'https://github.com/codenameakshay/dartgo');
assert.equal(safeHref('javascript:alert(1)'), null);
assert.equal(safeHref('https://x.dev/"onclick="x'), null);

const html = fill(read('../index.html'), data);
assert.ok(!html.includes('{{'), 'a {{token}} was left in the page');
assert.ok(!html.includes('undefined'), 'a value is missing');
for (const r of data.releases) assert.ok(html.includes(`<b>${r.tag}</b>`), `${r.tag} is missing`);
for (const c of data.commands)
  for (const f of c.flags) assert.ok(html.includes(`<code>${esc(f.flag)}</code>`), `${f.flag} is missing`);
assert.throws(() => fill('{{nope}}', data), /unknown/);
assert.throws(() => fill('{{repo}}', { ...data, repoUrl: 'javascript:alert(1)' }), /unsafe repoUrl/);

// Releases use <h3> under <h2>Releases</h2> (no skipped heading level) and space-separated summary parts.
assert.ok(!html.includes('<h4>'), 'releases should not skip h3 to h4');
assert.ok(html.includes(`<b>${data.latestTag}</b> <span>Flutter `), 'release summary parts need separating spaces');
const preLabels = [...html.matchAll(/<pre tabindex="0" role="region" aria-label="([^"]+)">/g)].map((m) => m[1]);
assert.equal(new Set(preLabels).size, preLabels.length, 'code snippet aria-labels must be unique');

// A later release must not claim the older benchmark numbers.
const next = fill('{{tag}} {{benchTag}} {{benchFlutter}}', {
  ...data,
  latestTag: 'v9.9.9',
  supportedSdk: { ...data.supportedSdk, flutter: '3.99.0', flutterRange: '3.99.0–3.99.2' },
});
assert.equal(next, `v9.9.9 ${data.benchmarks.v060.tag} ${data.benchmarks.v060.sdkTarget.flutter}`);

// Future release (v0.7.0) with odd notes: CRLF, no assets, empty body, markup, {{x}}, $&, unusual platforms, unsafe hrefs.
assert.equal(
  parseReleaseHeadline('First line.\r\n\r\n- bullet one\r\n- bullet two', 'v0.7.0'),
  'First line.',
);
assert.equal(parseReleaseHeadline('', 'v0.7.0'), 'Release v0.7.0');
assert.deepEqual(
  parseReleaseHighlights('```yaml\r\n- uses: x\r\n```\r\n\r\n- Real item\r\n'),
  ['Real item'],
);
assert.deepEqual(
  detectSdkTarget('v0.7.0', 'Still Flutter 3.50.0 to 3.50.4 (Dart 3.14.0 to 3.14.4).'),
  { flutter: '3.50.0–3.50.4', dart: '3.14.0–3.14.4' },
);
assert.deepEqual(detectSdkTarget('v0.7.0', ''), {
  flutter: '3.50.0–3.50.4',
  dart: '3.14.0–3.14.4',
});

// A late fix for an old Flutter or a pre-release must not become the latest release.
assert.deepEqual(
  ['v0.1.10', 'v0.8.2', 'v0.10.0', 'v0.1.9'].map((tag_name) => ({ tag_name })).sort(newestFirst).map((r) => r.tag_name),
  ['v0.10.0', 'v0.8.2', 'v0.1.10', 'v0.1.9'],
);
assert.deepEqual(
  ['v0.9.0-rc1', 'v0.9.0', 'v0.9.0-rc2', 'v0.8.2'].map((tag_name) => ({ tag_name })).sort(newestFirst).map((r) => r.tag_name),
  ['v0.9.0', 'v0.9.0-rc2', 'v0.9.0-rc1', 'v0.8.2'],
);
assert.deepEqual(
  visibleReleases([
    { tag_name: 'v0.9.0-rc1', prerelease: true },
    { tag_name: 'v0.9.0', draft: true },
    { tag_name: 'v0.1.4' },
    { tag_name: 'v0.8.2' },
  ]).map((r) => r.tag_name),
  ['v0.8.2', 'v0.1.4'],
);

const oddEmpty = mapGitHubRelease(
  {
    tag_name: 'v0.7.0',
    name: 'dartgo v0.7.0',
    published_at: '',
    html_url: 'javascript:alert(1)',
    body: '',
    assets: [],
  },
  0,
  undefined,
);
const oddMarkup = mapGitHubRelease(
  {
    tag_name: 'v0.7.1',
    name: 'dartgo v0.7.1',
    published_at: '2027-01-02T00:00:00Z',
    html_url: 'https://github.com/codenameakshay/dartgo/releases/tag/v0.7.1',
    body: '<b>Hi</b> {{tag}} $& notes.\r\n\r\n- Keeps {{x}} and $& literal.\r\n',
    assets: [
      {
        name: 'checksums.txt',
        size: 300,
        browser_download_url: 'https://github.com/codenameakshay/dartgo/releases/download/v0.7.1/checksums.txt',
      },
      {
        name: 'dartgo-freebsd-riscv64.tar.gz',
        size: 12_000_000,
        browser_download_url: 'https://github.com/codenameakshay/dartgo/releases/download/v0.7.1/dartgo-freebsd-riscv64.tar.gz',
      },
      {
        name: 'bad.tar.gz',
        size: 500_000,
        browser_download_url: 'javascript:alert(1)',
      },
    ],
  },
  1,
  undefined,
);
const oddHtml = fill('{{releases}}', { ...data, latestTag: 'v0.7.0', releases: [oddEmpty, oddMarkup] });
assert.ok(!oddHtml.includes('<h3>Downloads</h3>\n    <ul class="files"></ul>'), 'empty assets must omit Downloads');
assert.ok(!oddHtml.includes('<ul></ul>'), 'empty highlights must omit empty ul');
assert.ok(!oddHtml.includes('javascript:'), 'unsafe release/asset URLs must never become hrefs');
assert.ok(oddHtml.includes('&lt;b&gt;Hi&lt;/b&gt; {{tag}} $&amp; notes.'), 'markup, {{tag}} and $& must stay literal text');
assert.ok(oddHtml.includes('Keeps {{x}} and $&amp; literal.'), 'tokens in highlights must not expand');
assert.ok(oddHtml.includes('>dartgo-freebsd-riscv64.tar.gz</a>'), 'unusual asset names must render safely');
assert.ok(
  oddHtml.indexOf('dartgo-freebsd-riscv64.tar.gz') < oddHtml.indexOf('SHA-256 checksums'),
  'checksums must appear last even with unusual assets',
);

assert.equal(projects(data).length, 9);
const swapped = structuredClone(data);
swapped.benchmarks.v060.test.reverse();
assert.throws(() => projects(swapped), /out of order/);

// Without GitHub, the build uses the snapshot, so it must know the measured release and stay sorted.
const snapshot = JSON.parse(read('../src/data/releases.snapshot.json'));
assert.ok(snapshot.some((r) => r.tag === data.benchmarks.v060.tag), 'releases.snapshot.json is out of date');
assert.deepEqual(
  snapshot.map((r) => r.tag),
  snapshot.map((r) => ({ tag_name: r.tag })).sort(newestFirst).map((r) => r.tag_name),
  'releases.snapshot.json must be ordered newestFirst',
);
assert.equal(snapshot.filter((r) => r.isLatest).length, 1, 'exactly one snapshot release must be latest');
assert.equal(snapshot[0].isLatest, true, 'first snapshot release must be latest');

// Built dist/index.html must use relative URLs for GitHub Pages sub-path deploys.
const distPath = new URL('../dist/index.html', import.meta.url);
if (fs.existsSync(distPath)) {
  const distHtml = fs.readFileSync(distPath, 'utf8');
  const rootUrls = [...distHtml.matchAll(/(?:href|src)="(\/[^/][^"]*)"/g)].map((m) => m[1]);
  assert.deepEqual(rootUrls, [], `dist/index.html has root-relative URLs: ${rootUrls.join(', ')}`);
}

console.log('all checks passed');
