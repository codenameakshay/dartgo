// Runs at build time only: fills the {{tokens}} of index.html from generated.json.
import type { CommandSpec, GeneratedSiteData, ReleaseEntry } from './types/data';
import type { Project } from './facts';

const INSTALL = 'curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh';

export const esc = (s: string) =>
  s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

export const safeHref = (url: string): string | null => {
  if (!url || /[\s<>"'`\u0000-\u001f]/.test(url)) return null;
  try {
    const u = new URL(url);
    return u.protocol === 'https:' ? url : null;
  } catch {
    return null;
  }
};

const escFlags = (s: string) => {
  let out = '';
  let last = 0;
  for (const m of s.matchAll(/(?<=^|[\s([{"'])--?[a-zA-Z][\w-]*/g)) {
    const i = m.index!;
    out += esc(s.slice(last, i)) + `<span class="flag">${esc(m[0])}</span>`;
    last = i + m[0].length;
  }
  return out + esc(s.slice(last));
};

/** Escaped text with `code`, **bold**, [label](https://...) and --flags turned into HTML. */
export function inline(s: string, allowLink = true, allowBold = true): string {
  // Single-pass tokenizer: code spans are literal, link URLs are never rewritten, and tags stay balanced.
  const token = /`([^`]+)`|\[((?:[^\]`]|`[^`]+`)+)\]\((https:\/\/[^\s)]+)\)|\*\*((?:[^*`[]|\*(?!\*)|`[^`]+`|\[(?:[^\]`]|`[^`]+`)+\]\(https:\/\/[^\s)]+\)|\[[^\]]*\])+?)\*\*/g;
  let out = '';
  let last = 0;
  for (const m of s.matchAll(token)) {
    const i = m.index!;
    const [full, code, linkLabel, linkUrl, bold] = m;
    if (code !== undefined) {
      out += escFlags(s.slice(last, i)) + `<code>${esc(code)}</code>`;
      last = i + full.length;
    } else if (linkUrl !== undefined) {
      const href = allowLink ? safeHref(linkUrl) : null;
      if (href) {
        out += escFlags(s.slice(last, i)) + `<a href="${esc(href)}">${inline(linkLabel, false, allowBold)}</a>`;
        last = i + full.length;
      }
    } else if (bold !== undefined && allowBold) {
      out += escFlags(s.slice(last, i)) + `<strong>${inline(bold, allowLink, false)}</strong>`;
      last = i + full.length;
    }
  }
  return out + escFlags(s.slice(last));
}

const snippet = (text: string, label: string) =>
  `<div class="snippet"><pre tabindex="0" role="region" aria-label="${esc(label)}">${esc(text)}</pre></div>`;
const list = (items: string[]) =>
  items.length ? `<ul>${items.map((i) => `<li>${inline(i)}</li>`).join('')}</ul>` : '';
const fold = (title: string, body: string) =>
  `<details><summary>${title}</summary><div class="fold">${body}</div></details>`;
const pairs = (items: [string, string][]) =>
  `<dl class="pairs">${items.map(([t, d]) => `<div><dt>${t}</dt><dd>${d}</dd></div>`).join('')}</dl>`;

function command(c: CommandSpec, repo: string) {
  return `<article class="command" id="${esc(c.id)}">
  <div>
    <h3>dartgo ${esc(c.id)}</h3>
    <p>Replaces <code>${esc(c.replaces)}</code></p>
    <p><a href="${esc(repo)}/blob/main/${esc(c.docPath)}">Full ${esc(c.id)} documentation</a></p>
  </div>
  <div>
    <p>${inline(c.whyFaster)}</p>
    ${snippet(c.examples.join('\n'), `dartgo ${c.id} examples`)}
    ${fold(`Options <span>${c.flags.length}</span>`, pairs(c.flags.map((f) => [`<code>${esc(f.flag)}</code>`, inline(f.notes)])))}
    ${fold('When it runs the stock command', `<p>It prints one line to stderr first, for example:</p>${snippet(c.handoffExample, `dartgo ${c.id} hand-off message`)}${list(c.handoffTriggers)}`)}
    ${fold('Known differences', list(c.knownDifferences))}
    ${fold(
      'Versions and checks',
      `<p>${inline(c.sdkRequirement)}</p>${pairs([
        ...c.highlights.map((h): [string, string] => [inline(h.label), inline(h.value)]),
        ...c.verificationChecks.map((v): [string, string] => [
          inline(v.label),
          `${inline(v.detail)}${v.command ? `<br><code>${esc(v.command)}</code>` : ''}`,
        ]),
      ])}`,
    )}
  </div>
</article>`;
}

const day = (iso: string) => {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return new Intl.DateTimeFormat('en-US', { dateStyle: 'medium', timeZone: 'UTC' }).format(d);
};

function release(r: ReleaseEntry, i: number) {
  const assets = r.assets ?? [];
  const isChecksum = (a: ReleaseEntry['assets'][number]) => /checksum/i.test(a.name);
  const ordered = [
    ...assets.filter((a) => !isChecksum(a)).reverse(),
    ...assets.filter(isChecksum),
  ];
  const files = ordered
    .map((a) => {
      const label = esc(a.platform ?? a.name);
      const href = safeHref(a.downloadUrl);
      const size = a.sizeBytes > 1e5 ? ` ${(a.sizeBytes / 2 ** 20).toFixed(1)} MiB` : '';
      return `<li>${href ? `<a href="${esc(href)}">${label}</a>` : label}${size}</li>`;
    })
    .join('');
  const formattedDay = r.publishedAt ? day(r.publishedAt) : '';
  const sdkFlutter = r.sdkTarget?.flutter;
  const notesHref = safeHref(r.htmlUrl);
  const parts = [
    r.headline ? `<p>${inline(r.headline)}</p>` : '',
    list(r.highlights ?? []),
    r.installSnippet ? `<h3>Install this version</h3>\n    ${snippet(r.installSnippet, `Install ${r.tag}`)}` : '',
    files ? `<h3>Downloads</h3>\n    <ul class="files">${files}</ul>` : '',
    notesHref ? `<p><a href="${esc(notesHref)}">Full ${esc(r.tag)} notes on GitHub</a></p>` : '',
  ].filter(Boolean);
  const summaryParts = [
    `<b>${esc(r.tag)}</b>`,
    sdkFlutter ? `<span>Flutter ${esc(sdkFlutter)}</span>` : '',
    formattedDay ? `<time datetime="${esc(r.publishedAt)}">${formattedDay}</time>` : '',
  ].filter(Boolean);
  return `<details${i ? '' : ' open'}>
  <summary>${summaryParts.join(' ')}</summary>
  <div class="fold">
    ${parts.join('\n    ')}
  </div>
</details>`;
}

/** Only the medians the page shows; generated.json is 730 KB. */
export function projects(data: GeneratedSiteData): Project[] {
  const b = data.benchmarks.v060;
  const pair = (p: { stock: { median: number }; dartgo: { median: number } }) => ({
    stock: p.stock.median,
    dartgo: p.dartgo.median,
  });
  return b.projects.map(({ name }, i) => {
    const [a, f, t] = [b.analyze[i], b.format[i], b.test[i]];
    if ([a, f, t].some((r) => r.project !== name)) throw new Error('benchmark rows out of order');
    if (!a.edited) throw new Error(`${name} has no run after an edit`);
    return {
      name,
      cold: { stock: a.coldStock.median, dartgo: a.dartgo.median },
      edit: pair(a.edited),
      format: pair(f),
      test: t.run1 && pair(t.run1),
      testWarm: t.warmRuns && pair(t.warmRuns),
    };
  });
}

export function fill(html: string, data: GeneratedSiteData) {
  const b = data.benchmarks.v060;
  const sdk = data.supportedSdk;
  const repo = safeHref(data.repoUrl);
  if (!repo) throw new Error(`unsafe repoUrl: ${data.repoUrl}`);
  const ci = `- uses: subosito/flutter-action@v2
  with:
    flutter-version: ${sdk.flutter}
- uses: codenameakshay/dartgo@${data.latestTag}
- run: flutter pub get
- run: dartgo format --output=none --set-exit-if-changed .
- run: dartgo analyze
- run: dartgo test`;
  const tokens: Record<string, string> = {
    repo: esc(repo),
    tag: esc(data.latestTag),
    flutterRange: esc(sdk.flutterRange ?? sdk.flutter),
    dartRange: esc(sdk.dartRange ?? sdk.dart),
    old: esc(sdk.previousReleaseFor347),
    // The version that was measured, which can be older than the latest release.
    benchTag: esc(b.tag),
    benchFlutter: esc(b.sdkTarget.flutter),
    pairs: String(b.measuredPairCount),
    install: snippet(INSTALL, 'Install command'),
    ci: snippet(ci, 'GitHub Actions steps'),
    commands: data.commands.map((c) => command(c, repo)).join('\n'),
    releases: data.releases.map(release).join('\n'),
  };
  return html.replace(/\{\{(\w+)\}\}/g, (_, k: string) => {
    if (!(k in tokens)) throw new Error(`index.html: unknown {{${k}}}`);
    return tokens[k];
  });
}
