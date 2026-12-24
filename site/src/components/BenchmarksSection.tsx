import { Fragment, useId, useMemo, useState } from 'react';
import type { GeneratedSiteData } from '../types/data';
import {
  BenchmarkChart,
  type AnalyzeMode,
  type FormatFilter,
  type SortOption,
  type TestMode,
} from './BenchmarkChart';
import './BenchmarksSection.css';
import { AlertTriangleIcon, ShieldCheckIcon } from './Icons';
import { MethodologyDrawer } from './MethodologyDrawer';
import { ParityMatrix } from './ParityMatrix';
import { SegmentedControl, type SegmentedOption } from './SegmentedControl';

// Peak memory of dartgo analyze with its cache off, over all projects of each run.
const ANALYZE_RSS: Record<DatasetId, string> = {
  v060: '1.1–3.7 GiB',
  v050: '1.1–3.6 GiB',
  v040: '1.5–3.8 GiB',
  v030: '1.3–4.1 GiB',
  v020rc1: '1.3–4.4 GiB',
  v010: '1.3–4.4 GiB',
};

type ObservatoryView = 'analyze' | 'format' | 'test' | 'parity';
type DatasetId = 'v060' | 'v050' | 'v040' | 'v030' | 'v020rc1' | 'v010';

export interface BenchmarksSectionProps {
  benchmarks: GeneratedSiteData['benchmarks'];
  repoUrl: string;
}

const DATASET_OPTIONS: readonly SegmentedOption<DatasetId>[] = [
  { value: 'v060', label: 'v0.6.0 · Latest' },
  { value: 'v050', label: 'v0.5.0' },
  { value: 'v040', label: 'v0.4.0' },
  { value: 'v030', label: 'v0.3.0' },
  { value: 'v020rc1', label: 'v0.2.0-rc1' },
  { value: 'v010', label: 'v0.1.0 · 3.47' },
];

const ANALYZE_MODE_OPTIONS: readonly SegmentedOption<AnalyzeMode>[] = [
  { value: 'cold', label: 'vs Cold CI' },
  { value: 'warm', label: 'vs Warm Local' },
];

const LATEST: DatasetId = 'v060';

const ANALYZE_EDITED_OPTION: SegmentedOption<AnalyzeMode> = { value: 'edited', label: 'After an Edit' };
const ANALYZE_CACHED_OPTION: SegmentedOption<AnalyzeMode> = { value: 'cached', label: 'Both Cached' };
const FORMAT_CACHED_OPTION: SegmentedOption<FormatFilter> = { value: 'cached', label: 'dartgo Cached' };

const TEST_MODE_OPTIONS: readonly SegmentedOption<TestMode>[] = [
  { value: 'run1', label: 'First Run (CI)' },
  { value: 'warm', label: 'Repeat Runs 2–3' },
];

const FORMAT_FILTER_OPTIONS: readonly SegmentedOption<FormatFilter>[] = [
  { value: 'all', label: 'All Projects' },
  { value: 'native', label: 'Native Fast-Path' },
];

export function BenchmarksSection({
  benchmarks,
  repoUrl,
}: BenchmarksSectionProps) {
  const [view, setView] = useState<ObservatoryView>('analyze');
  const [datasetId, setDatasetId] = useState<DatasetId>(LATEST);
  const [analyzeModeRaw, setAnalyzeMode] = useState<AnalyzeMode>('cold');
  const [testMode, setTestMode] = useState<TestMode>('warm');
  const [formatFilterRaw, setFormatFilter] = useState<FormatFilter>('all');
  const [sortByRaw, setSortBy] = useState<SortOption>('speedup-desc');
  const sortSelectId = useId();

  const dataset = benchmarks[datasetId];
  // Only v0.5.0+ datasets measure dartgo's caches; older ones fall back to the default mode.
  const hasCachedAnalyze = dataset.analyze.some((r) => Boolean(r.dartgoCached));
  const hasCachedFormat = dataset.format.some((r) => Boolean(r.dartgoCached));
  const hasEdited = dataset.analyze.some((r) => Boolean(r.edited));
  const hasFormatHandoffs = dataset.format.some((r) => r.path === 'hand-off');
  const analyzeMode: AnalyzeMode =
    (analyzeModeRaw === 'cached' && !hasCachedAnalyze) || (analyzeModeRaw === 'edited' && !hasEdited)
      ? 'cold'
      : analyzeModeRaw;
  const formatFilter: FormatFilter =
    (formatFilterRaw === 'cached' && !hasCachedFormat) || (formatFilterRaw === 'native' && !hasFormatHandoffs)
      ? 'all'
      : formatFilterRaw;
  const showsEdited = view === 'analyze' && analyzeMode === 'edited';
  // Memory was not measured after an edit, so there is nothing to sort by.
  const sortBy: SortOption = showsEdited && sortByRaw === 'rss-desc' ? 'speedup-desc' : sortByRaw;
  // Cached runs in milliseconds come from the edit file, and their stock runs from the main one.
  const showsBothFiles =
    (view === 'analyze' && analyzeMode === 'cached') || (view === 'format' && formatFilter === 'cached');
  const sourceFiles = !dataset.editSourceFile
    ? [dataset.sourceFile]
    : showsEdited
      ? [dataset.editSourceFile]
      : showsBothFiles
        ? [dataset.sourceFile, dataset.editSourceFile]
        : [dataset.sourceFile];
  const hasHandoffs = hasFormatHandoffs || dataset.handoffs.length > 0;

  const analyzeModeOptions = useMemo<readonly SegmentedOption<AnalyzeMode>[]>(
    () => [
      ...ANALYZE_MODE_OPTIONS,
      ...(hasEdited ? [ANALYZE_EDITED_OPTION] : []),
      ...(hasCachedAnalyze ? [ANALYZE_CACHED_OPTION] : []),
    ],
    [hasCachedAnalyze, hasEdited],
  );
  const formatFilterOptions = useMemo<readonly SegmentedOption<FormatFilter>[]>(
    () => [
      ...FORMAT_FILTER_OPTIONS.filter((o) => o.value !== 'native' || hasFormatHandoffs),
      ...(hasCachedFormat ? [FORMAT_CACHED_OPTION] : []),
    ],
    [hasCachedFormat, hasFormatHandoffs],
  );

  const viewOptions = useMemo<readonly SegmentedOption<ObservatoryView>[]>(
    () => [
      { value: 'analyze', label: 'Analyze' },
      { value: 'format', label: 'Format' },
      { value: 'test', label: 'Test' },
      {
        value: 'parity',
        label: 'Parity Matrix',
        badge:
          dataset.parity.length > 0
            ? `${dataset.measuredPairCount}/${dataset.measuredPairCount}`
            : undefined,
      },
    ],
    [dataset.parity.length, dataset.measuredPairCount],
  );

  const contextNote = useMemo(() => {
    if (view === 'analyze') {
      if (analyzeMode === 'edited') {
        return 'A new comment line at the end of the largest file in lib/, then analyze again. Both tools are warm: dartgo uses its background worker, flutter analyze its ~/.dartServer cache. An edit that changes a declaration takes longer. gallery’s file is 50,527 lines of generated code.';
      }
      if (analyzeMode === 'cached') {
        return `Unchanged repeat runs: dartgo replays its analyze cache, flutter analyze uses its warm ~/.dartServer cache. Output is identical${hasEdited ? ' and goes to a file; on a terminal, dartgo takes 6 to 11 ms, and 73 ms on gallery' : ''}.`;
      }
      if (analyzeMode === 'cold') {
        return `Fresh ~/.dartServer cache cleared before stock runs. dartgo analyzes in one cold Go process with its cache off (${ANALYZE_RSS[datasetId]} peak RSS).`;
      }
      return hasCachedAnalyze
        ? `Warm local runs: flutter analyze keeps a resident analysis server cache; dartgo is timed here with its own cache off. See ${hasEdited ? 'After an Edit and ' : ''}Both Cached for dartgo with its cache.`
        : 'Warm local runs favor stock flutter analyze because its persistent Dart analysis server keeps a resident cache across invocations; dartgo runs fresh each time.';
    }
    if (view === 'test') {
      if (testMode === 'run1') {
        if (datasetId === 'v060' || datasetId === 'v050') {
          return 'First run in a fresh checkout with ~/.cache/dartgo cleared; dartgo compiles up to 60 test files per chunk with a resident frontend_server and caches the compiled Flutter framework for later projects.';
        }
        return datasetId === 'v040' || datasetId === 'v030'
          ? 'First run in a fresh checkout with ~/.cache/dartgo cleared; dartgo batches up to 30 tests via a resident frontend_server and native Go asset builder.'
          : 'First run in a fresh checkout includes initial kernel compilation; dartgo batches up to 30 tests per frontend_server invocation.';
      }
      return 'Repeat runs 2–3 reuse compiled test dill artifacts and run across long-lived flutter_tester workers.';
    }
    if (view === 'format') {
      if (formatFilter === 'cached') {
        if (!hasFormatHandoffs) {
          return 'Unchanged repeat runs: dartgo compares file metadata and prints the last result again. dart format has no cache.';
        }
        return 'Unchanged repeat runs: dartgo skips files its format cache already knows are formatted (pre-3.7 short-style packages hand off to dart format, are not cached and are left out here). dart format has no cache.';
      }
      if (formatFilter === 'native') {
        return 'Packages on Dart >= 3.7 tall style run natively in parallel across all CPU cores.';
      }
      if (!hasFormatHandoffs) {
        return 'Both dart_style styles run natively across all CPU cores, with dartgo’s cache off. provider, flutter_hooks, flutter_bloc and gallery use the pre-3.7 style, which older versions handed to dart format. The timer counts in 10 ms steps, so speed-ups of runs of 10 to 30 ms are rough.';
      }
      if (datasetId === 'v050' || datasetId === 'v040') {
        return 'Pre-3.7 short-style packages hand off to dart format (0–0.01s overhead on small packages).';
      }
      return datasetId === 'v030'
        ? 'Pre-3.7 short-style packages hand off to dart format (~0.07s overhead on small packages).'
        : 'Pre-3.7 short-style packages hand off to dart format with ~0.02–0.03s delegation overhead.';
    }
    return null;
  }, [view, analyzeMode, testMode, formatFilter, datasetId, hasCachedAnalyze, hasEdited, hasFormatHandoffs]);

  return (
    <section
      id="benchmarks"
      className="section"
      aria-labelledby="benchmarks-heading"
    >
      <div className="container">
        <div className="section-header section-header--split">
          <div>
            <h2 id="benchmarks-heading" className="section-title">
              Benchmarks across public Flutter projects
            </h2>
            <p className="section-lead">
              Sequential {showsEdited ? '' : 'paired '}runs on a 4-vCPU Linux VM from{' '}
              {sourceFiles.map((file, idx) => (
                <Fragment key={file}>
                  {idx > 0 && ' and '}
                  <code className="mono">{file}</code>
                </Fragment>
              ))}{' '}
              — showing every win, memory cost{hasHandoffs ? ', warm-server trade-off, and safe hand-off' : ' and warm-server trade-off'}.
            </p>
          </div>
          <div className="bm-meta-strip">
            <span className="badge badge--neutral">
              {dataset.recordCount} raw records
            </span>
            {dataset.measuredPairCount > 0 && (
              <span className="badge badge--faster">
                <ShieldCheckIcon size={12} strokeWidth={2} />
                <span>{dataset.measuredPairCount} measured pairs</span>
              </span>
            )}
          </div>
        </div>

        <div className="sheet bm-toolbar">
          <div className="bm-toolbar__primary">
            <SegmentedControl
              options={viewOptions}
              value={view}
              onChange={setView}
              ariaLabel="Benchmark command view"
            />
            <SegmentedControl
              options={DATASET_OPTIONS}
              value={datasetId}
              onChange={setDatasetId}
              ariaLabel="Benchmark dataset version"
              size="sm"
            />
          </div>

          {view !== 'parity' && (
            <div className="bm-toolbar__secondary">
              <div className="bm-toolbar__context">
                {view === 'analyze' && (
                  <SegmentedControl
                    options={analyzeModeOptions}
                    value={analyzeMode}
                    onChange={setAnalyzeMode}
                    ariaLabel="Analyze baseline mode"
                    size="sm"
                  />
                )}
                {view === 'test' && (
                  <SegmentedControl
                    options={TEST_MODE_OPTIONS}
                    value={testMode}
                    onChange={setTestMode}
                    ariaLabel="Test phase mode"
                    size="sm"
                  />
                )}
                {view === 'format' && (
                  <SegmentedControl
                    options={formatFilterOptions}
                    value={formatFilter}
                    onChange={setFormatFilter}
                    ariaLabel="Format path filter"
                    size="sm"
                  />
                )}
                {contextNote && <p className="bm-mode-note">{contextNote}</p>}
              </div>

              <div className="bm-sort">
                <label htmlFor={sortSelectId} className="bm-sort__label">
                  Sort by
                </label>
                <select
                  id={sortSelectId}
                  className="bm-sort__select"
                  value={sortBy}
                  onChange={(e) => setSortBy(e.target.value as SortOption)}
                >
                  <option value="speedup-desc">Speed-up (high to low)</option>
                  <option value="project-asc">Project (A–Z)</option>
                  <option value="stock-desc">Stock time</option>
                  <option value="rss-desc" disabled={showsEdited}>Peak RSS</option>
                </select>
              </div>
            </div>
          )}
        </div>

        {datasetId !== LATEST &&
          dataset.corrections &&
          dataset.corrections.length > 0 && (
            <div
              className={`bm-notice ${datasetId === 'v010' ? 'bm-notice--warn' : 'bm-notice--info'}`}
              role="status"
            >
              <AlertTriangleIcon
                size={18}
                strokeWidth={1.75}
                className="bm-notice__icon"
              />
              <div className="bm-notice__list">
                <div className="bm-notice__title">
                  Archive measurement notes ({dataset.tag})
                </div>
                {dataset.corrections.map((item, idx) => (
                  <p key={idx}>{item}</p>
                ))}
              </div>
            </div>
          )}

        {dataset.summaryBullets.length > 0 && view !== 'parity' && (
          <div className="bm-summary-strip">
            {dataset.summaryBullets.slice(0, 3).map((bullet, idx) => {
              const colonIdx = bullet.indexOf(':');
              const lead = colonIdx > 0 ? bullet.slice(0, colonIdx + 1) : '';
              const body = colonIdx > 0 ? bullet.slice(colonIdx + 1) : bullet;
              return (
                <div className="bm-summary-cell" key={idx}>
                  {lead && <strong>{lead}</strong>}
                  <span>{body}</span>
                </div>
              );
            })}
          </div>
        )}

        {view === 'parity' ? (
          <ParityMatrix
            dataset={dataset}
            onSwitchToCurrent={
              datasetId !== LATEST
                ? () => setDatasetId(LATEST)
                : undefined
            }
          />
        ) : (
          <BenchmarkChart
            command={view}
            dataset={dataset}
            analyzeMode={analyzeMode}
            testMode={testMode}
            formatFilter={formatFilter}
            sortBy={sortBy}
          />
        )}

        <MethodologyDrawer
          key={dataset.id}
          dataset={dataset}
          repoUrl={repoUrl}
        />
      </div>
    </section>
  );
}
