import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import type { BenchmarkDataset, CommandName, ExecutionPath } from '../types/data';
import { CheckCircleIcon, PlayIcon, RotateCcwIcon } from './Icons';
import { SegmentedControl, type SegmentedOption } from './SegmentedControl';

type ChronometerCommand = 'analyze_cold' | 'format' | 'test_run1' | 'test_warm';

const COMMAND_OPTIONS: readonly SegmentedOption<ChronometerCommand>[] = [
  { value: 'analyze_cold', label: 'analyze cold' },
  { value: 'format', label: 'format' },
  { value: 'test_run1', label: 'test run 1' },
  { value: 'test_warm', label: 'test warm' },
];

const FEATURED_PROJECTS = [
  'provider',
  'go_router',
  'flutter_hooks',
  'flutter_bloc',
  'wonderous',
] as const;

type FeaturedProject = (typeof FEATURED_PROJECTS)[number];

interface ResolvedMeasurement {
  status: 'measured' | 'not_run';
  command: CommandName;
  cliInvocation: string;
  stockLabel: string;
  path: ExecutionPath;
  stockSeconds: number;
  dartgoSeconds: number;
  speedup: number;
  dartgoPeakMb: number | null;
  paritySummary: string;
  handoffStderr?: string;
  notRunNote?: string;
}

function getPreferredReducedMotion(): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) return false;
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

function parseExitSummary(exits: string): string {
  const parts = exits.split('/');
  return parts[1] ?? parts[0] ?? '0';
}

function extractFirstRecordCount(records: string): string {
  const first = records.split(',')[0]?.trim();
  return first || records;
}

function resolveMeasurement(
  dataset: BenchmarkDataset,
  cmd: ChronometerCommand,
  project: string,
): ResolvedMeasurement {
  const parity = dataset.parity.find((row) => row.project === project);
  const projectMeta = dataset.projects.find((p) => p.name === project);

  if (cmd === 'analyze_cold') {
    const row = dataset.analyze.find((r) => r.project === project);
    const handoff = dataset.handoffs.find(
      (h) => h.project === project && h.command === 'analyze',
    );
    if (!row) {
      return {
        status: 'not_run',
        command: 'analyze',
        cliInvocation: 'dartgo analyze',
        stockLabel: 'flutter analyze (cold)',
        path: 'not run',
        stockSeconds: 0,
        dartgoSeconds: 0,
        speedup: 0,
        dartgoPeakMb: 0,
        paritySummary: 'No measurement recorded',
        notRunNote: projectMeta?.suiteNote,
      };
    }

    const exitCode = parity ? parseExitSummary(parity.analyzeExits) : '0';
    const diag = parity?.diagnosticLines ?? '0/0';
    return {
      status: 'measured',
      command: 'analyze',
      cliInvocation: 'dartgo analyze',
      stockLabel: 'flutter analyze (cold)',
      path: row.path,
      stockSeconds: row.coldStock.median,
      dartgoSeconds: row.dartgo.median,
      speedup: row.vsColdSpeedup,
      dartgoPeakMb: row.dartgo.peakMb,
      paritySummary: `${diag} diagnostics identical · exit ${exitCode}`,
      handoffStderr: row.path === 'hand-off' ? handoff?.stderrLine : undefined,
    };
  }

  if (cmd === 'format') {
    const row = dataset.format.find((r) => r.project === project);
    const handoff = dataset.handoffs.find(
      (h) => h.project === project && h.command === 'format',
    );
    if (!row) {
      return {
        status: 'not_run',
        command: 'format',
        cliInvocation: 'dartgo format .',
        stockLabel: 'dart format',
        path: 'not run',
        stockSeconds: 0,
        dartgoSeconds: 0,
        speedup: 0,
        dartgoPeakMb: 0,
        paritySummary: 'No measurement recorded',
        notRunNote: projectMeta?.suiteNote,
      };
    }

    const exitCode = parity ? parseExitSummary(parity.formatExits) : '0';
    return {
      status: 'measured',
      command: 'format',
      cliInvocation: 'dartgo format .',
      stockLabel: 'dart format',
      path: row.path,
      stockSeconds: row.stock.median,
      dartgoSeconds: row.dartgo.median,
      speedup: row.speedup,
      dartgoPeakMb: row.dartgo.peakMb,
      paritySummary: `Output & exit code identical · exit ${exitCode}`,
      handoffStderr: row.path === 'hand-off' ? handoff?.stderrLine : undefined,
    };
  }

  const row = dataset.test.find((r) => r.project === project);
  const handoff = dataset.handoffs.find(
    (h) => h.project === project && h.command === 'test',
  );
  const phase = cmd === 'test_run1' ? row?.run1 : row?.warmRuns;
  const stockLabel =
    cmd === 'test_run1' ? 'flutter test (run 1)' : 'flutter test (warm 2–3)';

  if (!row || row.path === 'not run' || !phase) {
    return {
      status: 'not_run',
      command: 'test',
      cliInvocation: 'dartgo test',
      stockLabel,
      path: 'not run',
      stockSeconds: 0,
      dartgoSeconds: 0,
      speedup: 0,
      dartgoPeakMb: 0,
      paritySummary: 'Skipped by harness',
      notRunNote:
        row?.note ??
        projectMeta?.suiteNote ??
        'No test suite was measured for this project.',
    };
  }

  const exitCode = parity ? parseExitSummary(parity.testExits) : '0';
  const records = parity
    ? extractFirstRecordCount(parity.normalizedTestRecords)
    : '0/0';
  return {
    status: 'measured',
    command: 'test',
    cliInvocation: 'dartgo test',
    stockLabel,
    path: row.path,
    stockSeconds: phase.stock.median,
    dartgoSeconds: phase.dartgo.median,
    speedup: phase.speedup,
    dartgoPeakMb: phase.dartgo.peakMb,
    paritySummary: `${records} test records ${records.split('/')[0] === records.split('/')[1] ? 'identical' : 'stock/dartgo'} · exit ${exitCode}`,
    handoffStderr: row.path === 'hand-off' ? handoff?.stderrLine : undefined,
  };
}

function getOutcomeBadge(m: ResolvedMeasurement): {
  label: string;
  tone: 'faster' | 'slower' | 'handoff' | 'neutral';
} {
  if (m.status === 'not_run') {
    return { label: 'Not run', tone: 'neutral' };
  }
  if (m.path === 'hand-off') {
    return { label: 'Handed off', tone: 'handoff' };
  }
  if (m.speedup >= 1) {
    return { label: `${m.speedup.toFixed(2)}× faster`, tone: 'faster' };
  }
  return { label: `${m.speedup.toFixed(2)}× slower`, tone: 'slower' };
}

export function ChronometerReplay({
  dataset,
}: {
  dataset: BenchmarkDataset;
}) {
  const [command, setCommand] = useState<ChronometerCommand>('analyze_cold');
  const [project, setProject] = useState<FeaturedProject>('provider');
  // Starts primed (bars at zero, "Timing…") so the result never flashes before the first run.
  const [isPlaying, setIsPlaying] = useState(() => !getPreferredReducedMotion());

  const rootRef = useRef<HTMLDivElement | null>(null);
  const dartgoRowRef = useRef<HTMLDivElement | null>(null);
  const stockFillRef = useRef<HTMLDivElement | null>(null);
  const dartgoFillRef = useRef<HTMLDivElement | null>(null);
  const stockTimeRef = useRef<HTMLSpanElement | null>(null);
  const dartgoTimeRef = useRef<HTMLSpanElement | null>(null);
  const rafIdRef = useRef<number | null>(null);

  const projectOptions = useMemo<readonly SegmentedOption<FeaturedProject>[]>(
    () =>
      FEATURED_PROJECTS.filter((name) =>
        dataset.projects.some((p) => p.name === name),
      ).map((name) => ({ value: name, label: name })),
    [dataset.projects],
  );

  const measurement = useMemo(
    () => resolveMeasurement(dataset, command, project),
    [dataset, command, project],
  );

  const maxSeconds = useMemo(() => {
    if (measurement.status !== 'measured') return 1;
    return Math.max(measurement.stockSeconds, measurement.dartgoSeconds, 0.01);
  }, [measurement]);

  const stopAnimation = useCallback(() => {
    if (rafIdRef.current !== null) {
      window.cancelAnimationFrame(rafIdRef.current);
      rafIdRef.current = null;
    }
  }, []);

  const applyRestingState = useCallback(
    (m: ResolvedMeasurement, maxVal: number) => {
      const stockRatio = m.status === 'measured' ? m.stockSeconds / maxVal : 0;
      const dartgoRatio = m.status === 'measured' ? m.dartgoSeconds / maxVal : 0;

      if (stockFillRef.current) {
        stockFillRef.current.style.transform = `scaleX(${stockRatio})`;
      }
      if (dartgoFillRef.current) {
        dartgoFillRef.current.style.transform = `scaleX(${dartgoRatio})`;
      }
      if (stockTimeRef.current) {
        stockTimeRef.current.textContent = `${m.stockSeconds.toFixed(2)}s`;
      }
      if (dartgoTimeRef.current) {
        dartgoTimeRef.current.textContent = `${m.dartgoSeconds.toFixed(2)}s`;
      }
      if (m.status === 'measured') {
        dartgoRowRef.current?.setAttribute('data-finished', 'true');
      } else {
        dartgoRowRef.current?.removeAttribute('data-finished');
      }
    },
    [],
  );

  // Becomes true after the first automatic run or manual selection; from then on
  // every command/project switch replays the race instead of snapping to the result.
  const hasPlayedRef = useRef(false);
  const [landed, setLanded] = useState(false);
  const measurementRef = useRef(measurement);
  const maxSecondsRef = useRef(maxSeconds);

  const primeZeroState = useCallback(() => {
    dartgoRowRef.current?.removeAttribute('data-finished');
    if (stockFillRef.current) stockFillRef.current.style.transform = 'scaleX(0)';
    if (dartgoFillRef.current) dartgoFillRef.current.style.transform = 'scaleX(0)';
    if (stockTimeRef.current) stockTimeRef.current.textContent = '0.00s';
    if (dartgoTimeRef.current) dartgoTimeRef.current.textContent = '0.00s';
  }, []);

  const play = useCallback(
    (m: ResolvedMeasurement, maxVal: number) => {
      stopAnimation();

      if (m.status !== 'measured' || getPreferredReducedMotion()) {
        setLanded(false);
        setIsPlaying(false);
        applyRestingState(m, maxVal);
        return;
      }

      hasPlayedRef.current = true;
      setLanded(false);
      primeZeroState();
      // Real ratio, compressed: the stock run always takes the same wall time on
      // screen, so the dartgo bar finishes at its true fraction of it.
      const playbackDurationMs = maxVal > 1.5 ? 1600 : 1000;
      // Clock starts on the first frame: a rAF timestamp can predate performance.now().
      let startTime: number | null = null;
      setIsPlaying(true);

      const step = (now: number) => {
        startTime ??= now;
        const progress = Math.min(1, Math.max(0, (now - startTime) / playbackDurationMs));
        const simulatedSeconds = progress * maxVal;
        const currentStock = Math.min(m.stockSeconds, simulatedSeconds);
        const currentDartgo = Math.min(m.dartgoSeconds, simulatedSeconds);

        if (stockFillRef.current) {
          stockFillRef.current.style.transform = `scaleX(${currentStock / maxVal})`;
        }
        if (dartgoFillRef.current) {
          dartgoFillRef.current.style.transform = `scaleX(${currentDartgo / maxVal})`;
        }
        if (stockTimeRef.current) {
          stockTimeRef.current.textContent = `${currentStock.toFixed(2)}s`;
        }
        if (dartgoTimeRef.current) {
          dartgoTimeRef.current.textContent = `${currentDartgo.toFixed(2)}s`;
        }
        if (currentDartgo >= m.dartgoSeconds) {
          dartgoRowRef.current?.setAttribute('data-finished', 'true');
        }

        if (progress < 1) {
          rafIdRef.current = window.requestAnimationFrame(step);
        } else {
          rafIdRef.current = null;
          setIsPlaying(false);
          setLanded(true);
        }
      };

      rafIdRef.current = window.requestAnimationFrame(step);
    },
    [stopAnimation, applyRestingState, primeZeroState],
  );

  useLayoutEffect(() => {
    measurementRef.current = measurement;
    maxSecondsRef.current = maxSeconds;

    if (hasPlayedRef.current) {
      play(measurement, maxSeconds);
    } else if (measurement.status === 'measured' && !getPreferredReducedMotion()) {
      setLanded(false);
      setIsPlaying(true);
      primeZeroState();
    } else {
      setLanded(false);
      setIsPlaying(false);
      applyRestingState(measurement, maxSeconds);
    }
    return stopAnimation;
  }, [measurement, maxSeconds, play, stopAnimation, applyRestingState, primeZeroState]);

  // First run starts on its own when the instrument is on screen.
  useEffect(() => {
    const node = rootRef.current;
    if (!node) return;
    if (typeof IntersectionObserver === 'undefined') {
      if (!hasPlayedRef.current) {
        hasPlayedRef.current = true;
        play(measurementRef.current, maxSecondsRef.current);
      }
      return;
    }
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry?.isIntersecting) return;
        const viewportHeight = entry.rootBounds?.height || window.innerHeight;
        const visibleEnough =
          entry.intersectionRatio >= 0.6 ||
          (viewportHeight > 0 && entry.intersectionRect.height >= viewportHeight * 0.6);
        if (!visibleEnough) return;
        observer.disconnect();
        if (!hasPlayedRef.current) {
          hasPlayedRef.current = true;
          play(measurementRef.current, maxSecondsRef.current);
        }
      },
      { threshold: [0.05, 0.08, 0.12, 0.18, 0.27, 0.4, 0.6] },
    );
    observer.observe(node);
    return () => observer.disconnect();
  }, [play]);

  function handleCommandChange(next: ChronometerCommand) {
    hasPlayedRef.current = true;
    setCommand(next);
  }

  function handleProjectChange(next: FeaturedProject) {
    hasPlayedRef.current = true;
    setProject(next);
  }

  function handleReplay() {
    play(measurement, maxSeconds);
  }

  const outcome = getOutcomeBadge(measurement);
  const badgeTone = isPlaying ? 'neutral' : outcome.tone;
  const badgeLabel = isPlaying ? 'Timing…' : outcome.label;

  return (
    <div
      ref={rootRef}
      className="sheet--elevated dg-chrono"
      aria-label="Interactive benchmark wall-clock chronometer"
    >
      <div className="dg-chrono__head">
        <div className="dg-chrono__title-group">
          <h2 className="dg-chrono__title">Wall-clock chronometer</h2>
          <span className="badge badge--neutral">{dataset.tag}</span>
        </div>

        <button
          type="button"
          className="btn btn--secondary btn--sm btn--has-leading-icon pressable dg-chrono__replay-btn"
          onClick={handleReplay}
          disabled={measurement.status !== 'measured'}
        >
          {isPlaying ? (
            <RotateCcwIcon size={14} strokeWidth={1.75} />
          ) : (
            <PlayIcon size={14} strokeWidth={1.75} />
          )}
          <span>{isPlaying ? 'Restart' : 'Replay run'}</span>
        </button>
      </div>

      <div className="dg-chrono__controls">
        <SegmentedControl
          ariaLabel="Select benchmark command"
          options={COMMAND_OPTIONS}
          value={command}
          onChange={handleCommandChange}
          size="sm"
          fullWidth
        />
        <SegmentedControl
          ariaLabel="Select benchmark project"
          options={projectOptions}
          value={project}
          onChange={handleProjectChange}
          size="sm"
          fullWidth
        />
      </div>

      <div className="dg-chrono__stage">
        <div className="dg-chrono__stage-top">
          <span className="dg-chrono__cmd-label">
            {measurement.cliInvocation}{' '}
            <span className="dg-chrono__cmd-sub">· {project}</span>
          </span>
          <span
            className={`badge badge--${badgeTone}${landed ? ' dg-chrono__badge--landed' : ''}`}
            aria-live="polite"
          >
            {badgeLabel}
          </span>
        </div>

        {measurement.status === 'measured' ? (
          <>
            <div className="dg-chrono__tracks">
              <div className="dg-chrono__row">
                <div className="dg-chrono__row-meta">
                  <span className="dg-chrono__tool dg-chrono__tool--stock">
                    {measurement.stockLabel}
                  </span>
                  <span
                    ref={stockTimeRef}
                    className="dg-chrono__time dg-chrono__time--stock"
                  >
                    {measurement.stockSeconds.toFixed(2)}s
                  </span>
                </div>
                <div className="dg-chrono__track">
                  <div
                    ref={stockFillRef}
                    className="dg-chrono__fill dg-chrono__fill--stock"
                    style={{
                      transform: `scaleX(${measurement.stockSeconds / maxSeconds})`,
                    }}
                  />
                </div>
              </div>

              <div className="dg-chrono__row" ref={dartgoRowRef}>
                <div className="dg-chrono__row-meta">
                  <span className="dg-chrono__tool">
                    <span>dartgo {measurement.command}</span>
                    <span
                      className={`dg-chrono__path-tag ${
                        measurement.path === 'hand-off'
                          ? 'dg-chrono__path-tag--handoff'
                          : ''
                      }`}
                    >
                      {measurement.path}
                    </span>
                  </span>
                  <span ref={dartgoTimeRef} className="dg-chrono__time">
                    {measurement.dartgoSeconds.toFixed(2)}s
                  </span>
                </div>
                <div className="dg-chrono__track">
                  <div
                    ref={dartgoFillRef}
                    className={`dg-chrono__fill ${
                      measurement.path === 'hand-off'
                        ? 'dg-chrono__fill--handoff'
                        : 'dg-chrono__fill--dartgo'
                    }`}
                    style={{
                      transform: `scaleX(${measurement.dartgoSeconds / maxSeconds})`,
                    }}
                  />
                </div>
              </div>
            </div>

            <div className="dg-chrono__scale" aria-hidden="true">
              <span>0.00s</span>
              <span>{(maxSeconds / 2).toFixed(2)}s</span>
              <span>{maxSeconds.toFixed(2)}s</span>
            </div>
          </>
        ) : (
          <div className="dg-chrono__not-run">
            <span className="dg-chrono__not-run-title">
              Not run on {project}
            </span>
            <span>{measurement.notRunNote}</span>
          </div>
        )}

        <div className="dg-chrono__footer">
          <div className="dg-chrono__parity-row">
            <span className="dg-chrono__parity-check">
              <CheckCircleIcon
                size={15}
                strokeWidth={1.75}
                className="dg-chrono__parity-icon"
              />
              <span>{measurement.paritySummary}</span>
            </span>
            {measurement.status === 'measured' && measurement.dartgoPeakMb !== null && (
              <span className="dg-chrono__rss">
                peak {measurement.dartgoPeakMb.toFixed(1)} MiB
              </span>
            )}
          </div>

          {measurement.handoffStderr && (
            <div className="dg-chrono__handoff-note">
              {measurement.handoffStderr}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
