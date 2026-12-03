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

type ObservatoryView = 'analyze' | 'format' | 'test' | 'parity';
type DatasetId = 'v040' | 'v030' | 'v020rc1' | 'v010';

export interface BenchmarksSectionProps {
  benchmarks: GeneratedSiteData['benchmarks'];
  repoUrl: string;
}

const DATASET_OPTIONS: readonly SegmentedOption<DatasetId>[] = [
  { value: 'v040', label: 'v0.4.0 · Latest' },
  { value: 'v030', label: 'v0.3.0' },
  { value: 'v020rc1', label: 'v0.2.0-rc1' },
  { value: 'v010', label: 'v0.1.0 · 3.47' },
];

const ANALYZE_MODE_OPTIONS: readonly SegmentedOption<AnalyzeMode>[] = [
  { value: 'cold', label: 'vs Cold CI' },
  { value: 'warm', label: 'vs Warm Local' },
];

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
  const [datasetId, setDatasetId] = useState<DatasetId>('v040');
  const [analyzeMode, setAnalyzeMode] = useState<AnalyzeMode>('cold');
  const [testMode, setTestMode] = useState<TestMode>('warm');
  const [formatFilter, setFormatFilter] = useState<FormatFilter>('all');
  const [sortBy, setSortBy] = useState<SortOption>('speedup-desc');
  const sortSelectId = useId();

  const dataset = benchmarks[datasetId];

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
      if (analyzeMode === 'cold') {
        const rssRange =
          datasetId === 'v040' ? '1.5–3.8 GiB' : datasetId === 'v030' ? '1.3–4.1 GiB' : '1.3–4.4 GiB';
        return `Fresh ~/.dartServer cache cleared before stock runs. dartgo analyzes in one cold Go process (${rssRange} peak RSS).`;
      }
      return 'Warm local runs favor stock flutter analyze because its persistent Dart analysis server keeps a resident cache across invocations; dartgo runs fresh each time.';
    }
    if (view === 'test') {
      if (testMode === 'run1') {
        return datasetId === 'v040' || datasetId === 'v030'
          ? 'First run in a fresh checkout with ~/.cache/dartgo cleared; dartgo batches up to 30 tests via a resident frontend_server and native Go asset builder.'
          : 'First run in a fresh checkout includes initial kernel compilation; dartgo batches up to 30 tests per frontend_server invocation.';
      }
      return 'Repeat runs 2–3 reuse compiled test dill artifacts and run across long-lived flutter_tester workers.';
    }
    if (view === 'format') {
      if (formatFilter === 'native') {
        return 'Packages on Dart >= 3.7 tall style run natively in parallel across all CPU cores.';
      }
      if (datasetId === 'v040') {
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
                <span>{dataset.measuredPairCount} paired runs</span>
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
                    options={ANALYZE_MODE_OPTIONS}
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
                    options={FORMAT_FILTER_OPTIONS}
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

        {datasetId !== 'v040' &&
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
              datasetId !== 'v040' ? () => setDatasetId('v040') : undefined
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
