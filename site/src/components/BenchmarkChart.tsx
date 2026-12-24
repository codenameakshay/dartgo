import { useEffect, useId, useMemo, useRef, useState, type CSSProperties } from 'react';
import type {
  BenchmarkDataset,
  BenchmarkProjectMeta,
  CommandName,
  ExecutionPath,
  GalleryPhaseRun,
  MetricStats,
  TestPhaseComparison,
} from '../types/data';
import {
  AlertTriangleIcon,
  ChevronRightIcon,
  ExternalLinkIcon,
  GitCommitIcon,
  TerminalIcon,
} from './Icons';

export type AnalyzeMode = 'cold' | 'warm' | 'cached' | 'edited';
export type TestMode = 'run1' | 'warm';
export type FormatFilter = 'all' | 'native' | 'cached';
export type SortOption = 'speedup-desc' | 'project-asc' | 'stock-desc' | 'rss-desc';

export interface BenchmarkChartProps {
  command: CommandName;
  dataset: BenchmarkDataset;
  analyzeMode: AnalyzeMode;
  testMode: TestMode;
  formatFilter: FormatFilter;
  sortBy: SortOption;
}

interface NormalizedChartRow {
  project: string;
  path: ExecutionPath;
  stock: MetricStats | null;
  dartgo: MetricStats | null;
  speedup: number | null;
  isLowerBound?: boolean;
  editedFile?: string;
  editedLines?: string;
  note?: string;
  coldNote?: string;
  coldStockSingle?: MetricStats;
  vsColdSingleSpeedup?: number;
  allRunsSummary?: TestPhaseComparison | null;
}

// Below 10 ms, times measured to a tenth of a millisecond show it.
function formatMs(...seconds: number[]): string {
  const ms = seconds.map((sec) => Math.round(sec * 10000) / 10);
  const digits = ms.some((v) => v < 10 && !Number.isInteger(v)) ? 1 : 0;
  return ms.map((v) => v.toFixed(digits)).join('–');
}

function formatSeconds(sec: number, forceSeconds = false): string {
  if (!forceSeconds && sec >= 0 && Math.round(sec * 1000) < 100) {
    return `${formatMs(sec)} ms`;
  }
  return `${sec.toFixed(2)}s`;
}

function formatRange(stats: MetricStats): string {
  if (stats.count <= 1) {
    return '(1 run)';
  }
  if (stats.min >= 0 && Math.round(stats.max * 1000) < 100) {
    return `[${formatMs(stats.min, stats.max)} ms]`;
  }
  return `[${stats.min.toFixed(2)}–${stats.max.toFixed(2)}s]`;
}

function formatRss(mb: number | null): string {
  if (mb === null) return 'not measured';
  if (mb >= 1024) {
    return `${(mb / 1024).toFixed(2)} GiB (${Math.round(mb).toLocaleString('en-US')} MiB)`;
  }
  return `${mb.toFixed(1)} MiB`;
}

function formatRssCompact(mb: number | null): string {
  if (mb === null) return 'not measured';
  if (mb >= 1000) {
    return `${Math.round(mb).toLocaleString('en-US')} MiB`;
  }
  return `${mb.toFixed(1)} MiB`;
}

function parseWallSeconds(raw: string): number {
  const trimmed = raw.trim();
  if (trimmed.endsWith('ms')) {
    return parseFloat(trimmed.slice(0, -2)) / 1000;
  }
  if (trimmed.endsWith('s')) {
    return parseFloat(trimmed.slice(0, -1));
  }
  const parsed = parseFloat(trimmed);
  return Number.isFinite(parsed) ? parsed : 0;
}

function buildPhaseSegments(run: GalleryPhaseRun) {
  const load = parseWallSeconds(run.loadWall);
  const link = parseWallSeconds(run.linkWall);
  const analysis = parseWallSeconds(run.analysisWall);
  const total = Math.max(0.001, load + link + analysis);
  return {
    loadPct: (load / total) * 100,
    linkPct: (link / total) * 100,
    analysisPct: (analysis / total) * 100,
  };
}

function formatTick(value: number, max: number): string {
  if (value === 0) return '0s';
  if (max < 1) return `${value.toFixed(2)}s`;
  if (max < 10) return `${value.toFixed(1)}s`;
  return `${Math.round(value)}s`;
}

function getSpeedupBadge(row: NormalizedChartRow): {
  label: string;
  className: string;
} {
  if (row.path === 'not run' || row.speedup === null || !Number.isFinite(row.speedup)) {
    return { label: 'not run', className: 'badge badge--neutral' };
  }
  const isLower = Boolean(row.isLowerBound) && row.speedup >= 1;
  const ratio = isLower ? `≥${Math.floor(row.speedup)}×` : `${row.speedup.toFixed(row.speedup >= 100 ? 0 : 2)}×`;
  if (row.path === 'hand-off') {
    return { label: `hand-off · ${ratio}`, className: 'badge badge--handoff' };
  }
  if (row.speedup >= 1) {
    return { label: `${ratio} faster`, className: 'badge badge--faster' };
  }
  return { label: `${ratio} slower`, className: 'badge badge--slower' };
}

function getPathTag(path: ExecutionPath): { label: string; className: string } {
  if (path === 'native') {
    return { label: 'native', className: 'bm-path-tag bm-path-tag--native' };
  }
  if (path === 'hand-off') {
    return { label: 'hand-off', className: 'bm-path-tag bm-path-tag--handoff' };
  }
  return { label: 'not run', className: 'bm-path-tag bm-path-tag--notrun' };
}

export function BenchmarkChart({
  command,
  dataset,
  analyzeMode,
  testMode,
  formatFilter,
  sortBy,
}: BenchmarkChartProps) {
  const baseId = useId();
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});

  const projectMap = useMemo(() => {
    const map = new Map<string, BenchmarkProjectMeta>();
    for (const p of dataset.projects) {
      map.set(p.name, p);
    }
    return map;
  }, [dataset.projects]);

  const hasHandoffs = [...dataset.format, ...dataset.analyze, ...dataset.test].some((r) => r.path === 'hand-off');

  const rows = useMemo<NormalizedChartRow[]>(() => {
    let list: NormalizedChartRow[] = [];

    if (command === 'format') {
      const cached = formatFilter === 'cached';
      list = dataset.format
        .filter((r) => (formatFilter === 'native' ? r.path === 'native' : true))
        .filter((r) => !cached || (r.dartgoCached && r.path === 'native'))
        .map((r) => ({
          project: r.project,
          path: r.path,
          stock: r.stock,
          dartgo: cached ? (r.dartgoCached ?? null) : r.dartgo,
          speedup: cached ? (r.cachedSpeedup ?? null) : r.speedup,
          isLowerBound: cached && !r.cachedInMs && r.path !== 'hand-off' && (r.dartgoCached?.median ?? 1) <= 0.01,
        }));
    } else if (command === 'analyze') {
      const cached = analyzeMode === 'cached';
      list = dataset.analyze.filter((r) => !cached || r.dartgoCached).flatMap<NormalizedChartRow>((r) => {
        if (analyzeMode === 'edited') {
          if (!r.edited) return [];
          const { stock, dartgo, speedup, file, lines } = r.edited;
          return {
            project: r.project,
            path: r.path,
            stock,
            dartgo,
            speedup,
            editedFile: file,
            editedLines: `${lines.toLocaleString('en-US')} lines`,
          };
        }
        const isCold = analyzeMode === 'cold';
        return {
          project: r.project,
          path: r.path,
          stock: isCold ? r.coldStock : r.warmStock,
          dartgo: cached ? (r.dartgoCached ?? null) : r.dartgo,
          speedup: cached ? (r.vsWarmCachedSpeedup ?? null) : isCold ? r.vsColdSpeedup : r.vsWarmSpeedup,
          isLowerBound: cached && !r.cachedInMs && r.path !== 'hand-off' && (r.dartgoCached?.median ?? 1) <= 0.01,
          coldNote: isCold ? r.coldNote : undefined,
          coldStockSingle: isCold ? r.coldStockSingle : undefined,
          vsColdSingleSpeedup: isCold ? r.vsColdSingleSpeedup : undefined,
        };
      });
    } else {
      list = dataset.test.map((r) => {
        const phase = testMode === 'run1' ? r.run1 : r.warmRuns;
        return {
          project: r.project,
          path: r.path,
          stock: phase ? phase.stock : null,
          dartgo: phase ? phase.dartgo : null,
          speedup: phase ? phase.speedup : null,
          note: r.note,
          allRunsSummary: r.allRuns,
        };
      });
    }

    const sorted = [...list].sort((a, b) => {
      if (sortBy === 'project-asc') {
        return a.project.localeCompare(b.project);
      }

      const aNotRun = a.path === 'not run' || a.speedup === null || !Number.isFinite(a.speedup);
      const bNotRun = b.path === 'not run' || b.speedup === null || !Number.isFinite(b.speedup);
      if (aNotRun !== bNotRun) {
        return aNotRun ? 1 : -1;
      }

      if (sortBy === 'speedup-desc') {
        const aSpeedup = aNotRun ? -1 : (a.speedup ?? -1);
        const bSpeedup = bNotRun ? -1 : (b.speedup ?? -1);
        const diff = bSpeedup - aSpeedup;
        return diff !== 0 ? diff : a.project.localeCompare(b.project);
      }
      if (sortBy === 'stock-desc') {
        const diff = (b.stock?.median ?? -1) - (a.stock?.median ?? -1);
        return diff !== 0 ? diff : a.project.localeCompare(b.project);
      }
      // rss-desc
      const diff = (b.dartgo?.peakMb ?? -1) - (a.dartgo?.peakMb ?? -1);
      return diff !== 0 ? diff : a.project.localeCompare(b.project);
    });

    return sorted;
  }, [command, dataset, analyzeMode, testMode, formatFilter, sortBy]);

  const maxScaleSeconds = useMemo(() => {
    let maxVal = 0;
    for (const row of rows) {
      if (row.stock) {
        maxVal = Math.max(maxVal, row.stock.max, row.stock.median);
      }
      if (row.dartgo) {
        maxVal = Math.max(maxVal, row.dartgo.max, row.dartgo.median);
      }
    }
    if (maxVal <= 0) return 1;
    // Add 5% headroom so max whiskers never clip the right edge
    return maxVal * 1.05;
  }, [rows]);

  const stockLabel =
    command === 'format' ? 'dart' : 'flutter';

  function toggleRow(project: string) {
    const key = `${dataset.id}:${command}:${project}`;
    setExpanded((prev) => ({ ...prev, [key]: !prev[key] }));
  }

  const ticks = [0, 0.25, 0.5, 0.75, 1].map((f) =>
    formatTick(f * maxScaleSeconds, maxScaleSeconds),
  );

  // Bars grow from zero the first time the chart scrolls into view, staggered
  // down the list; afterwards they only tween between data sets.
  const rowsRef = useRef<HTMLDivElement | null>(null);
  const [reveal, setReveal] = useState<'hidden' | 'revealing' | 'shown'>('hidden');
  useEffect(() => {
    const node = rowsRef.current;
    const prefersReducedMotion =
      typeof window !== 'undefined' &&
      Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches);
    if (!node || prefersReducedMotion || typeof IntersectionObserver === 'undefined') {
      setReveal('shown');
      return;
    }
    let timer: number | undefined;
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry?.isIntersecting) return;
        const viewportHeight = entry.rootBounds?.height || window.innerHeight;
        const visibleEnough =
          entry.intersectionRatio >= 0.15 ||
          entry.boundingClientRect.height === 0 ||
          (viewportHeight > 0 && entry.intersectionRect.height >= viewportHeight * 0.15);
        if (!visibleEnough) return;
        observer.disconnect();
        setReveal('revealing');
        timer = window.setTimeout(() => setReveal('shown'), 1500);
      },
      { threshold: [0, 0.01, 0.03, 0.07, 0.15] },
    );
    observer.observe(node);
    return () => {
      observer.disconnect();
      window.clearTimeout(timer);
    };
  }, []);

  useEffect(() => {
    setReveal((prev) => (prev === 'revealing' ? 'shown' : prev));
  }, [command, dataset.id, analyzeMode, testMode, formatFilter, sortBy]);

  return (
    <div className="sheet bm-chart-sheet">
      <div className="bm-chart-header">
        <div className="bm-legend" aria-label="Chart legend">
          <span className="bm-legend__item">
            <span className="bm-swatch bm-swatch--stock" aria-hidden="true" />
            <span>Stock ({stockLabel})</span>
          </span>
          <span className="bm-legend__item">
            <span className="bm-swatch bm-swatch--dartgo" aria-hidden="true" />
            <span>dartgo (native)</span>
          </span>
          {hasHandoffs && (
            <span className="bm-legend__item">
              <span className="bm-swatch bm-swatch--handoff" aria-hidden="true" />
              <span>dartgo (hand-off)</span>
            </span>
          )}
          <span className="bm-legend__item">
            <span className="bm-swatch bm-swatch--whisker" aria-hidden="true" />
            <span>Min–max range</span>
          </span>
        </div>
        <div className="bm-scale-ticks" aria-hidden="true">
          <span>Scale:</span>
          {ticks.map((t, i) => (
            <span key={i}>
              {t}
              {i < ticks.length - 1 ? ' ·' : ''}
            </span>
          ))}
        </div>
      </div>

      <div className="bm-rows" ref={rowsRef} data-reveal={reveal}>
        {rows.map((row, rowIndex) => {
          const rowKey = `${dataset.id}:${command}:${row.project}`;
          const isExpanded = Boolean(expanded[rowKey]);
          const detailId = `${baseId}-detail-${row.project}`;
          const meta = projectMap.get(row.project);
          const badge = getSpeedupBadge(row);
          const pathTag = getPathTag(row.path);
          const handoffLogs = dataset.handoffs.filter(
            (h) => h.project === row.project && h.command === command,
          );
          const showGalleryDiag =
            command === 'analyze' &&
            row.project === 'gallery' &&
            Boolean(dataset.galleryDiagnostics);

          const stockScale =
            row.stock && maxScaleSeconds > 0
              ? Math.min(1, Math.max(0.012, row.stock.median / maxScaleSeconds))
              : 0;
          const dartgoScale =
            row.dartgo && maxScaleSeconds > 0
              ? Math.min(1, Math.max(0.012, row.dartgo.median / maxScaleSeconds))
              : 0;

          const stockWhiskerLeft =
            row.stock && maxScaleSeconds > 0
              ? (row.stock.min / maxScaleSeconds) * 100
              : 0;
          const stockWhiskerWidth =
            row.stock && maxScaleSeconds > 0
              ? Math.max(
                  0.6,
                  ((row.stock.max - row.stock.min) / maxScaleSeconds) * 100,
                )
              : 0;

          const dartgoWhiskerLeft =
            row.dartgo && maxScaleSeconds > 0
              ? (row.dartgo.min / maxScaleSeconds) * 100
              : 0;
          const dartgoWhiskerWidth =
            row.dartgo && maxScaleSeconds > 0
              ? Math.max(
                  0.6,
                  ((row.dartgo.max - row.dartgo.min) / maxScaleSeconds) * 100,
                )
              : 0;

          const sampleCount = Math.max(
            row.stock?.samples.length ?? 0,
            row.dartgo?.samples.length ?? 0,
          );
          const stockForceSeconds =
            row.stock !== null && Math.round(row.stock.max * 1000) >= 100;
          const dartgoForceSeconds =
            row.dartgo !== null && Math.round(row.dartgo.max * 1000) >= 100;

          return (
            <div
              className="bm-row"
              key={rowKey}
              style={{ '--i': Math.min(rowIndex, 9) } as CSSProperties}
            >
              <button
                type="button"
                className="bm-row__trigger"
                aria-expanded={isExpanded}
                aria-controls={detailId}
                onClick={() => toggleRow(row.project)}
              >
                <div className="bm-row__project">
                  <ChevronRightIcon
                    size={16}
                    strokeWidth={2}
                    className="bm-row__chevron"
                  />
                  <div className="bm-row__title-group">
                    <div className="bm-row__name-line">
                      <span className="bm-row__name">{row.project}</span>
                      <span className={pathTag.className}>{pathTag.label}</span>
                    </div>
                    <span className="bm-row__sub">
                      {row.editedFile
                        ? `${row.editedFile.split('/').pop()} · ${row.editedLines}`
                        : row.dartgo
                        ? `Peak RSS: ${formatRssCompact(row.dartgo.peakMb)}`
                        : 'Skipped by harness'}
                    </span>
                  </div>
                </div>

                <div className="bm-bars">
                  {row.stock && row.dartgo ? (
                    <>
                      <div className="bm-bar-line">
                        <span className="bm-bar-line__who">{stockLabel}</span>
                        <div className="bm-bar__track">
                          <div
                            className="bm-bar__fill bm-bar__fill--stock"
                            style={{ transform: `scaleX(${stockScale})` }}
                          />
                          {row.stock.count > 1 && row.stock.max > row.stock.min && (
                            <span
                              className="bm-whisker"
                              style={{
                                left: `${stockWhiskerLeft}%`,
                                width: `${stockWhiskerWidth}%`,
                              }}
                              aria-hidden="true"
                            >
                              <span className="bm-whisker__cap bm-whisker__cap--min" />
                              <span className="bm-whisker__cap bm-whisker__cap--max" />
                            </span>
                          )}
                        </div>
                        <span className="bm-bar-line__val">
                          <span className="bm-bar-line__sec">
                            {formatSeconds(row.stock.median, row.stock.count > 1 && stockForceSeconds)}
                          </span>
                          <span className="bm-bar-line__range">
                            {formatRange(row.stock)}
                          </span>
                        </span>
                      </div>

                      <div className="bm-bar-line">
                        <span className="bm-bar-line__who bm-bar-line__who--dartgo">
                          dartgo
                        </span>
                        <div className="bm-bar__track">
                          <div
                            className={
                              row.path === 'hand-off'
                                ? 'bm-bar__fill bm-bar__fill--handoff'
                                : 'bm-bar__fill bm-bar__fill--dartgo'
                            }
                            style={{ transform: `scaleX(${dartgoScale})` }}
                          />
                          {row.dartgo.count > 1 &&
                            row.dartgo.max > row.dartgo.min && (
                              <span
                                className="bm-whisker"
                                style={{
                                  left: `${dartgoWhiskerLeft}%`,
                                  width: `${dartgoWhiskerWidth}%`,
                                }}
                                aria-hidden="true"
                              >
                                <span className="bm-whisker__cap bm-whisker__cap--min" />
                                <span className="bm-whisker__cap bm-whisker__cap--max" />
                              </span>
                            )}
                        </div>
                        <span className="bm-bar-line__val">
                          <span className="bm-bar-line__sec">
                            {formatSeconds(row.dartgo.median, row.dartgo.count > 1 && dartgoForceSeconds)}
                          </span>
                          <span className="bm-bar-line__range">
                            {formatRange(row.dartgo)}
                          </span>
                        </span>
                      </div>
                    </>
                  ) : (
                    <div className="bm-notrun-note">
                      {row.note ??
                        'Not run in this command sweep.'}
                    </div>
                  )}
                </div>

                <div className="bm-row__outcome">
                  <span className={badge.className}>{badge.label}</span>
                  {row.stock && row.dartgo && row.stock.peakMb !== null && (
                    <span className="bm-row__rss-delta">
                      stock {formatRssCompact(row.stock.peakMb)}
                    </span>
                  )}
                </div>
              </button>

              {isExpanded && (
                <div
                  id={detailId}
                  className="bm-row__detail panel-enter"
                >
                  {meta && (
                    <div className="bm-detail-meta">
                      <a
                        href={meta.repoUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="bm-detail-link"
                      >
                        <span>{meta.repo}</span>
                        <ExternalLinkIcon size={13} strokeWidth={1.75} />
                      </a>
                      <a
                        href={`https://github.com/${meta.repo}/commit/${meta.sha}`}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="bm-detail-link mono"
                      >
                        <GitCommitIcon size={14} strokeWidth={1.75} />
                        <span>{meta.sha.slice(0, 8)}</span>
                      </a>
                      <span className="bm-detail-chip">
                        path: {meta.packagePath}
                      </span>
                      {meta.dartFilesLib !== undefined && (
                        <span className="bm-detail-chip">
                          lib: {meta.dartFilesLib} files
                        </span>
                      )}
                      {meta.dartFilesTest !== undefined && (
                        <span className="bm-detail-chip">
                          test: {meta.dartFilesTest} files
                        </span>
                      )}
                      {row.editedFile && (
                        <span className="bm-detail-chip">
                          edited: {row.editedFile} · {row.editedLines}
                        </span>
                      )}
                      {row.dartgo && row.stock && row.stock.peakMb !== null && (
                        <span className="bm-detail-chip">
                          Peak RSS: dartgo {formatRss(row.dartgo.peakMb)} vs stock{' '}
                          {formatRss(row.stock.peakMb)}
                        </span>
                      )}
                    </div>
                  )}

                  {(meta?.suiteNote || row.note) && (
                    <div className="bm-detail-note">
                      {row.note ?? meta?.suiteNote}
                    </div>
                  )}

                  {row.coldNote && (
                    <div className="bm-notice bm-notice--info" style={{ marginBottom: 0 }}>
                      <AlertTriangleIcon
                        size={16}
                        strokeWidth={1.75}
                        className="bm-notice__icon"
                      />
                      <div>
                        <div className="bm-notice__title">
                          5-run cold verification note
                        </div>
                        <p>{row.coldNote}</p>
                        {row.coldStockSingle && row.vsColdSingleSpeedup !== undefined && (
                          <p style={{ marginTop: 4 }}>
                            Single initial cold run:{' '}
                            <strong className="mono tabular">
                              {formatSeconds(row.coldStockSingle.median)}
                            </strong>{' '}
                            ({row.vsColdSingleSpeedup.toFixed(2)}× vs dartgo{' '}
                            <span className="mono tabular">
                              {row.dartgo ? formatSeconds(row.dartgo.median) : '—'}
                            </span>
                            ).
                          </p>
                        )}
                      </div>
                    </div>
                  )}

                  {command === 'test' && row.allRunsSummary && (
                    <div className="bm-detail-note">
                      All test runs (1–3) combined median: dartgo{' '}
                      <strong className="mono tabular">
                        {formatSeconds(row.allRunsSummary.dartgo.median)}
                      </strong>{' '}
                      vs stock{' '}
                      <strong className="mono tabular">
                        {formatSeconds(row.allRunsSummary.stock.median)}
                      </strong>{' '}
                      (<span className="mono tabular">{row.allRunsSummary.speedup.toFixed(2)}×</span>).
                    </div>
                  )}

                  {sampleCount > 0 && row.stock && row.dartgo && (
                    <div className="bm-table-wrap">
                      <table className="bm-table">
                        <thead>
                          <tr>
                            <th scope="col">Run</th>
                            <th scope="col" className="bm-table__num">
                              Stock
                            </th>
                            <th scope="col" className="bm-table__num">
                              dartgo
                            </th>
                            <th scope="col" className="bm-table__num">
                              Peak MiB (stock / dartgo)
                            </th>
                            <th scope="col" className="bm-table__num">
                              Exit (stock / dartgo)
                            </th>
                          </tr>
                        </thead>
                        <tbody>
                          {Array.from({ length: sampleCount }, (_, idx) => {
                            const sSample = row.stock?.samples[idx];
                            const dSample = row.dartgo?.samples[idx];
                            const runLabel =
                              sSample && dSample && sSample.run === dSample.run
                                ? `#${sSample.run}`
                                : `${sSample?.run ?? '—'} / ${dSample?.run ?? '—'}`;
                            return (
                              <tr key={idx}>
                                <td className="mono">{runLabel}</td>
                                <td className="bm-table__num">
                                  {sSample ? formatSeconds(sSample.seconds, stockForceSeconds) : '—'}
                                </td>
                                <td className="bm-table__num">
                                  {dSample ? formatSeconds(dSample.seconds, dartgoForceSeconds) : '—'}
                                </td>
                                <td className="bm-table__num">
                                  {sSample?.peakMb?.toFixed(1) ?? '—'} /{' '}
                                  {dSample?.peakMb?.toFixed(1) ?? '—'}
                                </td>
                                <td className="bm-table__num">
                                  {sSample ? sSample.exit : '—'} /{' '}
                                  {dSample ? dSample.exit : '—'}
                                </td>
                              </tr>
                            );
                          })}
                        </tbody>
                      </table>
                    </div>
                  )}

                  {handoffLogs.length > 0 && (
                    <div className="bm-stderr-list">
                      {handoffLogs.map((log, i) => (
                        <div className="bm-stderr-item" key={i}>
                          <div className="bm-stderr-item__head">
                            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                              <TerminalIcon size={13} strokeWidth={1.75} />
                              <span>
                                Verbatim hand-off stderr ({log.occurrences} runs)
                              </span>
                            </span>
                            <span>{log.files.join(', ')}</span>
                          </div>
                          <code className="bm-stderr-item__line">
                            {log.stderrLine}
                          </code>
                        </div>
                      ))}
                    </div>
                  )}

                  {showGalleryDiag && dataset.galleryDiagnostics && (
                    <div className="bm-gallery-diag">
                      <h3 className="bm-gallery-diag__title">
                        Gallery analyze diagnostics &amp; CPU profile
                      </h3>
                      <p className="bm-gallery-diag__copy">
                        {dataset.galleryDiagnostics.conclusion}
                      </p>

                      <div className="bm-phase-runs">
                        {dataset.galleryDiagnostics.phaseRuns.map((pr, idx) => {
                          const seg = buildPhaseSegments(pr);
                          return (
                            <div className="bm-phase-card" key={idx}>
                              <div className="bm-phase-card__head">
                                <span>{pr.label}</span>
                                <span className="mono tabular">
                                  {pr.reportedWall} ({pr.gnuTimeWallSeconds.toFixed(2)}s GNU time)
                                </span>
                              </div>
                              <div
                                className="bm-phase-bar"
                                role="img"
                                aria-label={`Load ${pr.loadWall}, Link ${pr.linkWall}, Analysis ${pr.analysisWall}`}
                              >
                                <div
                                  className="bm-phase-bar__seg--load"
                                  style={{ width: `${seg.loadPct}%` }}
                                  title={`Load: ${pr.loadWall}`}
                                />
                                <div
                                  className="bm-phase-bar__seg--link"
                                  style={{ width: `${seg.linkPct}%` }}
                                  title={`Link: ${pr.linkWall}`}
                                />
                                <div
                                  className="bm-phase-bar__seg--analysis"
                                  style={{ width: `${seg.analysisPct}%` }}
                                  title={`Analysis: ${pr.analysisWall}`}
                                />
                              </div>
                              <div className="bm-phase-stats">
                                <span>load: {pr.loadWall}</span>
                                <span>link: {pr.linkWall}</span>
                                <span>analysis: {pr.analysisWall}</span>
                                <span>
                                  peak: {(pr.gnuTimePeakKiB / 1024).toFixed(0)} MiB
                                </span>
                                <span>issues: {pr.issuesFound}</span>
                              </div>
                            </div>
                          );
                        })}
                      </div>

                      <div className="bm-cpu-summary">
                        <p className="bm-gallery-diag__copy">
                          <strong>CPU profile ({dataset.galleryDiagnostics.cpuProfileMeta.duration},{' '}
                          {dataset.galleryDiagnostics.cpuProfileMeta.totalSamples}):</strong>{' '}
                          {dataset.galleryDiagnostics.cpuProfileMeta.interpretation}{' '}
                          <span className="mono">
                            {dataset.galleryDiagnostics.cpuProfileMeta.droppedNote}
                          </span>
                        </p>
                        <div className="bm-table-wrap">
                          <table className="bm-table">
                            <thead>
                              <tr>
                                <th scope="col">Symbol</th>
                                <th scope="col" className="bm-table__num">
                                  Flat
                                </th>
                                <th scope="col" className="bm-table__num">
                                  Flat %
                                </th>
                                <th scope="col" className="bm-table__num">
                                  Cum
                                </th>
                                <th scope="col" className="bm-table__num">
                                  Cum %
                                </th>
                              </tr>
                            </thead>
                            <tbody>
                              {dataset.galleryDiagnostics.cpuProfileTop.slice(0, 9).map((node) => (
                                <tr key={node.symbol}>
                                  <td className="mono">{node.symbol}</td>
                                  <td className="bm-table__num">{node.flat}</td>
                                  <td className="bm-table__num">{node.flatPercent}</td>
                                  <td className="bm-table__num">{node.cum}</td>
                                  <td className="bm-table__num">{node.cumPercent}</td>
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        </div>
                      </div>
                    </div>
                  )}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
