import { useId, useMemo, useState, type ReactNode } from 'react';
import type {
  GeneratedSiteData,
  ReleaseAsset,
  ReleaseEntry,
  UnreleasedUpdate,
} from '../types/data';
import { CopyButton } from './CopyButton';
import {
  ArrowUpRightIcon,
  ChevronDownIcon,
  ClockIcon,
  CloseIcon,
  DownloadIcon,
  GitCommitIcon,
  PackageIcon,
  SearchIcon,
} from './Icons';
import { SegmentedControl, type SegmentedOption } from './SegmentedControl';
import './ReleasesSection.css';

export interface ReleasesSectionProps {
  releases: GeneratedSiteData['releases'];
  updates: GeneratedSiteData['updates'];
  latestTag?: string;
  repoUrl: string;
}

type SdkFilter = 'all' | '3.50.1' | '3.47';

function formatDate(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return new Intl.DateTimeFormat('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    timeZone: 'UTC',
  }).format(date);
}

function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '—';
  if (bytes < 1024) return `${bytes} B`;
  const mib = bytes / (1024 * 1024);
  if (mib >= 1) return `${mib.toFixed(1)} MiB`;
  const kib = bytes / 1024;
  return `${kib.toFixed(1)} KiB`;
}

function isSafeHttpUrl(url: string): boolean {
  return url.startsWith('https://') || url.startsWith('http://');
}

function renderInlineMarkdown(text: string, keyPrefix: string): ReactNode[] {
  const tokens: ReactNode[] = [];
  // Matches: `code`, **bold**, or [label](url)
  const pattern = /(`[^`]+`|\*\*[^*]+\*\*|\[[^\]]+\]\([^)]+\))/g;
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let tokenIndex = 0;

  while ((match = pattern.exec(text)) !== null) {
    if (match.index > lastIndex) {
      tokens.push(text.slice(lastIndex, match.index));
    }

    const token = match[0];
    const key = `${keyPrefix}-${tokenIndex++}`;

    if (token.startsWith('`') && token.endsWith('`')) {
      tokens.push(
        <code key={key} className="dg-md-inline-code">
          {token.slice(1, -1)}
        </code>,
      );
    } else if (token.startsWith('**') && token.endsWith('**')) {
      tokens.push(
        <strong key={key}>
          {renderInlineMarkdown(token.slice(2, -2), `${key}-b`)}
        </strong>,
      );
    } else if (token.startsWith('[')) {
      const linkMatch = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(token);
      if (linkMatch && isSafeHttpUrl(linkMatch[2])) {
        tokens.push(
          <a
            key={key}
            href={linkMatch[2]}
            target="_blank"
            rel="noopener noreferrer"
            className="dg-md-link"
          >
            {linkMatch[1]}
          </a>,
        );
      } else {
        tokens.push(token);
      }
    }

    lastIndex = pattern.lastIndex;
  }

  if (lastIndex < text.length) {
    tokens.push(text.slice(lastIndex));
  }

  return tokens;
}

type MarkdownBlock =
  | { type: 'heading'; level: number; text: string }
  | { type: 'paragraph'; text: string }
  | { type: 'list'; items: string[] }
  | { type: 'code'; lang: string; code: string }
  | { type: 'table'; headers: string[]; rows: string[][] };

function splitTableRow(line: string): string[] {
  return line
    .trim()
    .replace(/^\|/, '')
    .replace(/\|$/, '')
    .split('|')
    .map((cell) => cell.trim());
}

function isTableSeparator(line: string): boolean {
  const trimmed = line.trim();
  if (!trimmed.includes('|')) return false;
  const cells = splitTableRow(trimmed);
  return cells.length > 0 && cells.every((cell) => /^:?-{3,}:?$/.test(cell));
}

function parseMarkdownBlocks(body: string): MarkdownBlock[] {
  const lines = body.replace(/\r\n/g, '\n').split('\n');
  const blocks: MarkdownBlock[] = [];
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];
    const trimmed = line.trim();

    if (!trimmed) {
      i++;
      continue;
    }

    if (trimmed.startsWith('```')) {
      const lang = trimmed.slice(3).trim();
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        codeLines.push(lines[i]);
        i++;
      }
      i++; // skip closing fence
      blocks.push({
        type: 'code',
        lang,
        code: codeLines.join('\n').trimEnd(),
      });
      continue;
    }

    const headingMatch = /^(#{1,4})\s+(.+)$/.exec(trimmed);
    if (headingMatch) {
      blocks.push({
        type: 'heading',
        level: headingMatch[1].length,
        text: headingMatch[2].trim(),
      });
      i++;
      continue;
    }

    if (
      trimmed.includes('|') &&
      i + 1 < lines.length &&
      isTableSeparator(lines[i + 1])
    ) {
      const headers = splitTableRow(trimmed);
      i += 2;
      const rows: string[][] = [];
      while (
        i < lines.length &&
        lines[i].trim() !== '' &&
        lines[i].includes('|')
      ) {
        rows.push(splitTableRow(lines[i]));
        i++;
      }
      blocks.push({ type: 'table', headers, rows });
      continue;
    }

    if (/^[-*]\s+/.test(trimmed)) {
      const items: string[] = [];
      while (i < lines.length && /^[-*]\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^[-*]\s+/, ''));
        i++;
      }
      blocks.push({ type: 'list', items });
      continue;
    }

    const paraLines: string[] = [];
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !lines[i].trim().startsWith('```') &&
      !/^#{1,4}\s+/.test(lines[i].trim()) &&
      !/^[-*]\s+/.test(lines[i].trim()) &&
      !(
        lines[i].includes('|') &&
        i + 1 < lines.length &&
        isTableSeparator(lines[i + 1])
      )
    ) {
      paraLines.push(lines[i].trim());
      i++;
    }
    if (paraLines.length > 0) {
      blocks.push({ type: 'paragraph', text: paraLines.join(' ') });
    }
  }

  return blocks;
}

function MarkdownNotes({
  id,
  body,
  idPrefix,
}: {
  id?: string;
  body: string;
  idPrefix: string;
}) {
  const blocks = useMemo(() => parseMarkdownBlocks(body), [body]);

  return (
    <div id={id} className="dg-md">
      {blocks.map((block, index) => {
        const key = `${idPrefix}-blk-${index}`;
        if (block.type === 'heading') {
          return (
            <h4 key={key} className="dg-md__heading">
              {renderInlineMarkdown(block.text, key)}
            </h4>
          );
        }
        if (block.type === 'list') {
          return (
            <ul key={key} className="dg-md__list">
              {block.items.map((item, itemIdx) => (
                <li key={`${key}-li-${itemIdx}`}>
                  {renderInlineMarkdown(item, `${key}-li-${itemIdx}`)}
                </li>
              ))}
            </ul>
          );
        }
        if (block.type === 'table') {
          const numericCols = block.headers.map(
            (_, colIdx) =>
              block.rows.length > 0 &&
              block.rows.every((row) => /^\d/.test(row[colIdx] ?? '')),
          );
          return (
            <div key={key} className="bm-table-wrap">
              <table className="bm-table">
                <thead>
                  <tr>
                    {block.headers.map((cell, cellIdx) => (
                      <th
                        key={`${key}-th-${cellIdx}`}
                        scope="col"
                        className={
                          numericCols[cellIdx] ? 'bm-table__num' : undefined
                        }
                      >
                        {renderInlineMarkdown(cell, `${key}-th-${cellIdx}`)}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {block.rows.map((row, rowIdx) => (
                    <tr key={`${key}-tr-${rowIdx}`}>
                      {block.headers.map((_, cellIdx) => (
                        <td
                          key={`${key}-td-${rowIdx}-${cellIdx}`}
                          className={
                            numericCols[cellIdx] ? 'bm-table__num' : undefined
                          }
                        >
                          {renderInlineMarkdown(
                            row[cellIdx] ?? '',
                            `${key}-td-${rowIdx}-${cellIdx}`,
                          )}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          );
        }
        if (block.type === 'code') {
          return (
            <div key={key} className="dg-md__codeblock">
              <div className="dg-md__codebar">
                <span className="dg-md__codelang">
                  {block.lang || 'snippet'}
                </span>
                <CopyButton
                  text={block.code}
                  label={`Copy ${block.lang || 'code'} snippet`}
                  variant="dark"
                  size="sm"
                />
              </div>
              <pre className="dg-md__pre">
                <code>{block.code}</code>
              </pre>
            </div>
          );
        }
        return (
          <p key={key} className="dg-md__para">
            {renderInlineMarkdown(block.text, key)}
          </p>
        );
      })}
    </div>
  );
}

function UpdateCard({
  update,
  repoUrl,
  defaultOpenCommits,
}: {
  update: UnreleasedUpdate;
  repoUrl: string;
  defaultOpenCommits: boolean;
}) {
  const [commitsOpen, setCommitsOpen] = useState(defaultOpenCommits);

  return (
    <article className="sheet dg-update-card">
      <div className="dg-update-card__head">
        <div className="dg-update-card__meta">
          <a
            href={update.url}
            target="_blank"
            rel="noopener noreferrer"
            className="badge badge--cobalt dg-pr-link"
          >
            <span>PR #{update.prNumber}</span>
            <ArrowUpRightIcon size={12} strokeWidth={2} />
          </a>
          <span className="badge badge--neutral">{update.scope}</span>
        </div>

        <time
          dateTime={update.mergedAt}
          className="dg-update-card__date tabular-nums"
        >
          <ClockIcon size={13} strokeWidth={1.75} />
          <span>Merged {formatDate(update.mergedAt)}</span>
        </time>
      </div>

      <h3 className="dg-update-card__title">
        <a
          href={update.url}
          target="_blank"
          rel="noopener noreferrer"
          className="dg-update-card__title-link"
        >
          {update.title}
        </a>
      </h3>

      <ul className="dg-update-card__highlights">
        {update.highlights.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>

      {update.benchmarkHighlights && update.benchmarkHighlights.length > 0 && (
        <div className="dg-update-bench">
          <div className="dg-update-bench__label">
            Measured on main after merge
          </div>
          <dl className="dg-update-bench__grid">
            {update.benchmarkHighlights.map((bh) => (
              <div key={bh.project} className="dg-update-bench__cell">
                <dt>{bh.project}</dt>
                <dd className="tabular-nums">{bh.detail}</dd>
              </div>
            ))}
          </dl>
        </div>
      )}

      <div className="dg-update-commits">
        <button
          type="button"
          className="btn btn--ghost btn--sm dg-update-commits__toggle pressable"
          aria-expanded={commitsOpen}
          onClick={() => setCommitsOpen((prev) => !prev)}
        >
          <GitCommitIcon size={15} strokeWidth={1.75} />
          <span className="tabular-nums">
            {commitsOpen
              ? `Hide ${update.commits.length} ${
                  update.commits.length === 1 ? 'commit' : 'commits'
                }`
              : `Inspect ${update.commits.length} ${
                  update.commits.length === 1 ? 'commit' : 'commits'
                } on main`}
          </span>
          <ChevronDownIcon
            size={14}
            strokeWidth={1.75}
            className={
              commitsOpen ? 'dg-chevron dg-chevron--open' : 'dg-chevron'
            }
          />
        </button>

        {commitsOpen && (
          <ul className="dg-commit-list panel-enter">
            {update.commits.map((commit) => (
              <li key={commit.sha} className="dg-commit-list__row">
                <a
                  href={`${repoUrl}/commit/${commit.sha}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-commit-list__sha mono tabular-nums"
                >
                  {commit.sha}
                </a>
                <span className="dg-commit-list__msg">{commit.headline}</span>
                <time
                  dateTime={commit.date}
                  className="dg-commit-list__date tabular-nums"
                >
                  {formatDate(commit.date)}
                </time>
              </li>
            ))}
          </ul>
        )}
      </div>
    </article>
  );
}

function sortAssets(assets: ReleaseAsset[]): ReleaseAsset[] {
  const order = [
    'dartgo-darwin-arm64.tar.gz',
    'dartgo-darwin-amd64.tar.gz',
    'dartgo-linux-arm64.tar.gz',
    'dartgo-linux-amd64.tar.gz',
    'checksums.txt',
  ];
  return [...assets].sort((a, b) => {
    const idxA = order.indexOf(a.name);
    const idxB = order.indexOf(b.name);
    if (idxA === -1 && idxB === -1) return a.name.localeCompare(b.name);
    if (idxA === -1) return 1;
    if (idxB === -1) return -1;
    return idxA - idxB;
  });
}

function ReleaseCard({
  release,
  defaultExpanded,
}: {
  release: ReleaseEntry;
  defaultExpanded: boolean;
}) {
  const notesId = useId();
  const [assetsOpen, setAssetsOpen] = useState(defaultExpanded);
  const [notesOpen, setNotesOpen] = useState(defaultExpanded);
  const sortedAssets = useMemo(() => sortAssets(release.assets), [release.assets]);
  const hasHighlights = release.highlights.length > 0;
  const hasBody = release.body.trim().length > 0;
  const canToggleNotes = !defaultExpanded && hasHighlights && hasBody;
  const showFullNotes = hasBody && (defaultExpanded || !hasHighlights || notesOpen);

  return (
    <article
      className={
        release.isLatest
          ? 'sheet--elevated dg-release-card'
          : 'sheet dg-release-card'
      }
    >
      <header className="dg-release-card__head">
        <div className="dg-release-card__badges">
          <span className="dg-release-card__tag mono tabular-nums">
            {release.tag}
          </span>
          {release.isLatest && (
            <span className="badge badge--faster">Latest</span>
          )}
          <span className="badge badge--neutral tabular-nums">
            Flutter {release.sdkTarget.flutter} · Dart {release.sdkTarget.dart}
            {release.sdkTarget.dartStyle
              ? ` · dart_style ${release.sdkTarget.dartStyle}`
              : ''}
          </span>
        </div>

        <div className="dg-release-card__right">
          <time
            dateTime={release.publishedAt}
            className="dg-release-card__date tabular-nums"
          >
            {formatDate(release.publishedAt)}
          </time>
          <a
            href={release.htmlUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="btn btn--secondary btn--sm btn--has-trailing-icon pressable"
          >
            <span>GitHub release</span>
            <ArrowUpRightIcon size={14} strokeWidth={1.75} />
          </a>
        </div>
      </header>

      <h3 className="dg-release-card__headline">{release.headline}</h3>

      {showFullNotes ? (
        <MarkdownNotes id={notesId} body={release.body} idPrefix={release.tag} />
      ) : hasHighlights ? (
        <ul id={notesId} className="dg-md__list">
          {release.highlights.map((item, idx) => (
            <li key={`${release.tag}-hl-${idx}`}>
              {renderInlineMarkdown(item, `${release.tag}-hl-${idx}`)}
            </li>
          ))}
        </ul>
      ) : null}

      {canToggleNotes && (
        <button
          type="button"
          className="btn btn--ghost btn--sm dg-release-card__notes-toggle pressable"
          aria-expanded={notesOpen}
          aria-controls={notesId}
          onClick={() => setNotesOpen((prev) => !prev)}
        >
          <span>{notesOpen ? 'Show summary' : 'Read full release notes'}</span>
          <ChevronDownIcon
            size={14}
            strokeWidth={1.75}
            className={notesOpen ? 'dg-chevron dg-chevron--open' : 'dg-chevron'}
          />
        </button>
      )}

      <div className="dg-release-card__footer">
        <div className="dg-release-actions">
          <div className="dg-release-actions__head">
            <span className="dg-release-actions__label">
              GitHub Actions ({`codenameakshay/dartgo@${release.tag}`})
            </span>
            <CopyButton
              text={release.actionsSnippet}
              label={`Copy GitHub Actions snippet for ${release.tag}`}
              showLabel
              variant="light"
              size="sm"
            />
          </div>
          <pre className="dg-release-actions__pre">
            <code>{release.actionsSnippet}</code>
          </pre>
        </div>

        <div className="dg-release-assets">
          <button
            type="button"
            className="btn btn--secondary btn--sm dg-release-assets__toggle pressable"
            aria-expanded={assetsOpen}
            onClick={() => setAssetsOpen((prev) => !prev)}
          >
            <PackageIcon size={15} strokeWidth={1.75} />
            <span className="tabular-nums">
              Binary downloads &amp; checksums ({sortedAssets.length})
            </span>
            <ChevronDownIcon
              size={14}
              strokeWidth={1.75}
              className={
                assetsOpen ? 'dg-chevron dg-chevron--open' : 'dg-chevron'
              }
            />
          </button>

          {assetsOpen && (
            <ul className="dg-asset-list panel-enter">
              {sortedAssets.map((asset) => (
                <li key={asset.name} className="dg-asset-list__row">
                  <a
                    href={asset.downloadUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="dg-asset-list__link"
                  >
                    <span className="dg-asset-list__main">
                      <DownloadIcon size={15} strokeWidth={1.75} />
                      <code className="dg-asset-list__name">{asset.name}</code>
                      {asset.platform && (
                        <span className="dg-asset-list__platform">
                          {asset.platform}
                        </span>
                      )}
                    </span>
                    <span className="dg-asset-list__size mono tabular-nums">
                      {formatBytes(asset.sizeBytes)}
                    </span>
                  </a>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>
    </article>
  );
}

export function ReleasesSection({
  releases,
  updates,
  latestTag = 'v0.5.0',
  repoUrl,
}: ReleasesSectionProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const [sdkFilter, setSdkFilter] = useState<SdkFilter>('all');

  const counts = useMemo(() => {
    return {
      all: releases.length,
      v3501: releases.filter((r) => r.sdkTarget.flutter.includes('3.50.1'))
        .length,
      v347: releases.filter((r) => r.sdkTarget.flutter.startsWith('3.47'))
        .length,
    };
  }, [releases]);

  const sdkOptions: readonly SegmentedOption<SdkFilter>[] = [
    { value: 'all', label: 'All', badge: counts.all },
    { value: '3.50.1', label: 'Flutter 3.50.1', badge: counts.v3501 },
    { value: '3.47', label: 'Flutter 3.47', badge: counts.v347 },
  ];

  const filteredReleases = useMemo(() => {
    const query = searchQuery.trim().toLowerCase();
    return releases.filter((release) => {
      if (sdkFilter === '3.50.1' && !release.sdkTarget.flutter.includes('3.50.1')) {
        return false;
      }
      if (sdkFilter === '3.47' && !release.sdkTarget.flutter.startsWith('3.47')) {
        return false;
      }
      if (!query) return true;

      const haystack = [
        release.tag,
        release.name,
        release.headline,
        release.body,
        release.sdkTarget.flutter,
        release.sdkTarget.dart,
        ...release.highlights,
      ]
        .join('\n')
        .toLowerCase();

      return haystack.includes(query);
    });
  }, [releases, searchQuery, sdkFilter]);

  function clearFilters() {
    setSearchQuery('');
    setSdkFilter('all');
  }

  const hasActiveFilters = searchQuery.trim() !== '' || sdkFilter !== 'all';

  return (
    <section id="releases" className="section">
      <div className="container">
        {/* Recent PR Updates */}
        <div id="updates" className="dg-updates-block">
          <header className="section-header section-header--split">
            <div>
              <h2 className="section-title">
                Recent pull requests &amp; release updates
              </h2>
              <p className="section-lead">
                Engineering changes merged through <code>{latestTag}</code> on{' '}
                <code>main</code> — parallel analyze linking and GC tuning,
                disk SDK-version checks in format, resident test compiler,
                native <code>fix_data</code> validation, and compile-failure
                parity.
              </p>
            </div>
            <a
              href={`${repoUrl}/compare/v0.2.0...${latestTag}`}
              target="_blank"
              rel="noopener noreferrer"
              className="btn btn--secondary btn--has-trailing-icon pressable"
            >
              <span>Diff v0.2.0...{latestTag}</span>
              <ArrowUpRightIcon size={15} strokeWidth={1.75} />
            </a>
          </header>

          <div className="dg-updates-list">
            {updates.map((update, idx) => (
              <UpdateCard
                key={update.prNumber}
                update={update}
                repoUrl={repoUrl}
                defaultOpenCommits={idx === 0}
              />
            ))}
          </div>
        </div>

        {/* Releases & Changelogs */}
        <div className="dg-releases-block">
          <header className="section-header section-header--split">
            <div>
              <h2 className="section-title">Releases &amp; changelogs</h2>
              <p className="section-lead">
                Prebuilt tarballs with SHA-256 checksums for macOS and Linux,
                paired with pinned Flutter &amp; Dart SDK compatibility notes.
              </p>
            </div>
            <span className="dg-releases-count mono tabular-nums">
              Showing {filteredReleases.length} of {releases.length} releases
            </span>
          </header>

          <div className="dg-releases-toolbar">
            <div className="dg-search-field">
              <SearchIcon
                size={16}
                strokeWidth={1.75}
                className="dg-search-field__icon"
              />
              <input
                type="search"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Filter by tag, lint rule, SDK, or fix (e.g. fix_data, drift, 3.50.1)..."
                aria-label="Search releases and changelogs"
                className="dg-search-field__input"
              />
              {searchQuery && (
                <button
                  type="button"
                  className="dg-search-field__clear pressable"
                  aria-label="Clear search query"
                  onClick={() => setSearchQuery('')}
                >
                  <CloseIcon size={15} strokeWidth={1.75} />
                </button>
              )}
            </div>

            <SegmentedControl
              options={sdkOptions}
              value={sdkFilter}
              onChange={setSdkFilter}
              ariaLabel="Filter releases by Flutter SDK version"
            />
          </div>

          {filteredReleases.length === 0 ? (
            <div className="sheet dg-releases-empty">
              <p className="dg-releases-empty__title">
                No releases match{' '}
                {searchQuery.trim() ? (
                  <>
                    &ldquo;<code>{searchQuery.trim()}</code>&rdquo;
                  </>
                ) : (
                  'the selected SDK filter'
                )}
                .
              </p>
              <p className="dg-releases-empty__sub">
                Try searching for a tag like <code>{latestTag}</code>, a rule like{' '}
                <code>future_sync_value</code>, or reset filters to inspect all{' '}
                {releases.length} releases.
              </p>
              {hasActiveFilters && (
                <button
                  type="button"
                  className="btn btn--secondary pressable"
                  onClick={clearFilters}
                >
                  Clear filters
                </button>
              )}
            </div>
          ) : (
            <div className="dg-releases-list">
              {filteredReleases.map((release) => (
                <ReleaseCard
                  key={release.tag}
                  release={release}
                  defaultExpanded={release.isLatest}
                />
              ))}
            </div>
          )}
        </div>
      </div>
    </section>
  );
}
