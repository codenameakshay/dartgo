import { useId, useMemo, useState } from 'react';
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

// Filled from docs/benchmarks/v0.5.0-linux.jsonl (max dartgo analyze peak, cache off).
const V050_ANALYZE_RSS = '1.1–3.6 GiB';

type ObservatoryView = 'analyze' | 'format' | 'test' | 'parity';
type DatasetId = 'v050' | 'v040' | 'v030' | 'v020rc1' | 'v010';

export interface BenchmarksSectionProps {
  benchmarks: GeneratedSiteData['benchmarks'];
  repoUrl: string;
}

const DATASET_OPTIONS: readonly SegmentedOption<DatasetId>[] = [
  { value: 'v050', label: 'v0.5.0 · Latest' },
  { value: 'v040', label: 'v0.4.0' },
  { value: 'v030', label: 'v0.3.0' },
  { value: 'v020rc1', label: 'v0.2.0-rc1' },
  { value: 'v010', label: 'v0.1.0 · 3.47' },
];

const ANALYZE_MODE_OPTIONS: readonly SegmentedOption<AnalyzeMode>[] = [
  { value: 'cold', label: 'vs Cold CI' },
  { value: 'warm', label: 'vs Warm Local' },
];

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
  const [datasetId, setDatasetId] = useState<DatasetId>('v050');
  const [analyzeModeRaw, setAnalyzeMode] = useState<AnalyzeMode>('cold');
  const [testMode, setTestMode] = useState<TestMode>('warm');
  const [formatFilterRaw, setFormatFilter] = useState<FormatFilter>('all');
  const [sortBy, setSortBy] = useState<SortOption>('speedup-desc');
  const sortSelectId = useId();

  const dataset = benchmarks[datasetId];
  // Only v0.5.0+ datasets measure dartgo's caches; older ones fall back to the default mode.
  const hasCachedAnalyze = dataset.analyze.some((r) => Boolean(r.dartgoCached));
  const hasCachedFormat = dataset.format.some((r) => Boolean(r.dartgoCached));
  const analyzeMode: AnalyzeMode =
    analyzeModeRaw === 'cached' && !hasCachedAnalyze ? 'cold' : analyzeModeRaw;
  const formatFilter: FormatFilter =
    formatFilterRaw === 'cached' && !hasCachedFormat ? 'all' : formatFilterRaw;

  const analyzeModeOptions = useMemo<readonly SegmentedOption<AnalyzeMode>[]>(
    () =>
      hasCachedAnalyze
        ? [...ANALYZE_MODE_OPTIONS, ANALYZE_CACHED_OPTION]
        : ANALYZE_MODE_OPTIONS,
    [hasCachedAnalyze],
  );
  const formatFilterOptions = useMemo<readonly SegmentedOption<FormatFilter>[]>(
    () =>
      hasCachedFormat
        ? [...FORMAT_FILTER_OPTIONS, FORMAT_CACHED_OPTION]
        : FORMAT_FILTER_OPTIONS,
    [hasCachedFormat],
  );

  function handleDatasetChange(nextId: DatasetId) {
    setDatasetId(nextId);
    const nextDataset = benchmarks[nextId];
    if (!nextDataset.analyze.some((r) => Boolean(r.dartgoCached))) {
      setAnalyzeMode((prev) => (prev === 'cached' ? 'cold' : prev));
    }
    if (!nextDataset.format.some((r) => Boolean(r.dartgoCached))) {
      setFormatFilter((prev) => (prev === 'cached' ? 'all' : prev));
    }
  }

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
      if (analyzeMode === 'cached') {
        return 'Unchanged repeat runs: dartgo replays its analyze cache, flutter analyze uses its warm ~/.dartServer cache. Output is identical.';
      }
      if (analyzeMode === 'cold') {
        const rssRange =
          datasetId === 'v050' ? V050_ANALYZE_RSS : datasetId === 'v040' ? '1.5–3.8 GiB' : datasetId === 'v030' ? '1.3–4.1 GiB' : '1.3–4.4 GiB';
        return `Fresh ~/.dartServer cache cleared before stock runs. dartgo analyzes in one cold Go process with its cache off (${rssRange} peak RSS).`;
      }
      return datasetId === 'v050'
        ? 'Warm local runs: flutter analyze keeps a resident analysis server cache; dartgo is timed here with its own cache off. See Both Cached for dartgo with its cache.'
        : 'Warm local runs favor stock flutter analyze because its persistent Dart analysis server keeps a resident cache across invocations; dartgo runs fresh each time.';
    }
    if (view === 'test') {
      if (testMode === 'run1') {
        if (datasetId === 'v050') {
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
        return 'Unchanged repeat runs: dartgo skips files its format cache already knows are formatted (pre-3.7 short-style packages hand off to dart format, are not cached and are left out here). dart format has no cache.';
      }
      if (formatFilter === 'native') {
        return 'Packages on Dart >= 3.7 tall style run natively in parallel across all CPU cores.';
      }
      if (datasetId === 'v050' || datasetId === 'v040') {
        return 'Pre-3.7 short-style packages hand off to dart format (0–0.01s overhead on small packages).';
      }
      return datasetId === 'v030'
        ? 'Pre-3.7 short-style packages hand off to dart format (~0.07s overhead on small packages).'
        : 'Pre-3.7 short-style packages hand off to dart format with ~0.02–0.03s delegation overhead.';
    }
    return null;
  }, [view, analyzeMode, testMode, formatFilter, datasetId]);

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
              Sequential paired runs on a 4-vCPU Linux VM from{' '}
              <code className="mono">{dataset.sourceFile}</code>{' '}
              — showing every win, memory cost, warm-server trade-off, and safe hand-off.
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
              onChange={handleDatasetChange}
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
                  <option value="rss-desc">Peak RSS</option>
                </select>
              </div>
            </div>
          )}
        </div>

        {datasetId !== 'v050' &&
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
              datasetId !== 'v050'
                ? () => handleDatasetChange('v050')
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
