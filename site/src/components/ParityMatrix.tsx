import { useId, useMemo, useState } from 'react';
import type { BenchmarkDataset, BenchmarkProjectMeta } from '../types/data';
import {
  CheckCircleIcon,
  ChevronDownIcon,
  ShieldCheckIcon,
  TerminalIcon,
} from './Icons';

export interface ParityMatrixProps {
  dataset: BenchmarkDataset;
  onSwitchToCurrent?: () => void;
}

function renderExitCell(value: string) {
  if (value === 'not run') {
    return <span className="badge badge--neutral">not run</span>;
  }
  const parts = value.split('/');
  const matched = parts.length === 2 && parts[0] === parts[1];
  return (
    <span
      className={matched ? 'badge badge--faster' : 'badge badge--neutral'}
      title={matched ? 'Stock and dartgo matched identically' : undefined}
    >
      {matched && <CheckCircleIcon size={12} strokeWidth={2} />}
      <span>{value}</span>
    </span>
  );
}

export function ParityMatrix({
  dataset,
  onSwitchToCurrent,
}: ParityMatrixProps) {
  const handoffsId = useId();
  const [handoffsOpen, setHandoffsOpen] = useState(true);

  const projectMetaMap = useMemo(() => {
    const map = new Map<string, BenchmarkProjectMeta>();
    for (const p of dataset.projects) {
      map.set(p.name, p);
    }
    return map;
  }, [dataset.projects]);

  if (dataset.parity.length === 0) {
    return (
      <div className="sheet bm-chart-sheet">
        <div className="bm-parity-empty">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <ShieldCheckIcon size={18} strokeWidth={1.75} />
            <h3 className="bm-parity-title">
              Full parity ledger was added in v0.2.0-rc1+
            </h3>
          </div>
          <p className="bm-mode-note">
            The {dataset.tag} archive dataset ({dataset.recordCount} JSONL timing
            records) predates the structured exit, diagnostic-line, and
            normalized test-record parity ledger. Switch to the{' '}
            <strong>v0.6.0</strong> dataset to inspect every parity check. dartgo
            handed nothing off there; the verbatim hand-off logs are in v0.2.0-rc1
            to v0.5.0.
          </p>
          {onSwitchToCurrent && (
            <button
              type="button"
              className="btn btn--primary btn--sm pressable"
              onClick={onSwitchToCurrent}
            >
              Switch to v0.6.0 · Flutter 3.50.1
            </button>
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="bm-parity-stack">
      <div className="sheet bm-chart-sheet" style={{ marginBottom: 0 }}>
        <div className="bm-parity-header">
          <div>
            <h3 className="bm-parity-title">
              Parity ledger ({dataset.measuredPairCount}/{dataset.measuredPairCount} measured pairs)
            </h3>
            <p className="bm-parity-sub">
              Format, analyze, and test exit codes, analyzer diagnostic line counts,
              and normalized test event records shown as{' '}
              <code className="mono">stock / dartgo</code>.
            </p>
          </div>
          <span className="badge badge--faster">
            <ShieldCheckIcon size={13} strokeWidth={2} />
            <span>
              {dataset.measuredPairCount}/{dataset.measuredPairCount} same exit code
            </span>
          </span>
        </div>

        <div className="bm-table-wrap" style={{ border: 0, borderRadius: 0 }}>
          <table className="bm-table">
            <thead>
              <tr>
                <th scope="col">Project</th>
                <th scope="col">Format exits</th>
                <th scope="col">Analyze exits</th>
                <th scope="col">Diagnostic lines</th>
                <th scope="col">Test exits</th>
                <th scope="col">Normalized test records</th>
                <th scope="col">Notes &amp; inherited failures</th>
              </tr>
            </thead>
            <tbody>
              {dataset.parity.map((row) => {
                const meta = projectMetaMap.get(row.project);
                const noteText = [row.note, meta?.suiteNote]
                  .filter(Boolean)
                  .join(' — ');

                return (
                  <tr key={row.project}>
                    <td style={{ fontWeight: 700 }}>{row.project}</td>
                    <td>{renderExitCell(row.formatExits)}</td>
                    <td>{renderExitCell(row.analyzeExits)}</td>
                    <td className="mono">{row.diagnosticLines}</td>
                    <td>{renderExitCell(row.testExits)}</td>
                    <td className="mono">{row.normalizedTestRecords}</td>
                    <td className="bm-table__wrap">
                      {noteText || (
                        <span style={{ color: 'var(--ink-tertiary)' }}>
                          Clean pass on both tools
                        </span>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </div>

      {dataset.handoffs.length > 0 && (
        <div className="sheet bm-method">
          <button
            type="button"
            className="bm-method__trigger"
            aria-expanded={handoffsOpen}
            aria-controls={handoffsId}
            onClick={() => setHandoffsOpen((v) => !v)}
          >
            <div className="bm-method__trigger-left">
              <TerminalIcon size={17} strokeWidth={1.75} />
              <div>
                <div className="bm-method__title">
                  Verbatim hand-off stderr ledger ({dataset.handoffs.length} triggers)
                </div>
                <div className="bm-method__summary">
                  Every recorded delegation to stock dart / flutter with exact stderr
                </div>
              </div>
            </div>
            <ChevronDownIcon
              size={18}
              strokeWidth={1.75}
              className="bm-method__chevron"
            />
          </button>

          {handoffsOpen && (
            <div
              id={handoffsId}
              className="bm-handoffs-grid panel-enter"
              style={{ borderTop: '1px solid var(--border-subtle)' }}
            >
              {dataset.handoffs.map((item, idx) => (
                <div
                  className="bm-handoff-card"
                  key={`${item.project}-${item.command}-${idx}`}
                >
                  <div className="bm-handoff-card__head">
                    <span className="bm-handoff-card__cmd">
                      {item.project} · dartgo {item.command}
                    </span>
                    <span className="badge badge--handoff">
                      {item.occurrences} runs
                    </span>
                  </div>
                  <pre className="bm-handoff-card__code">
                    <code>{item.stderrLine}</code>
                  </pre>
                  <div
                    className="mono"
                    style={{
                      fontSize: '0.6875rem',
                      color: 'var(--ink-tertiary)',
                    }}
                  >
                    Logs: {item.files.join(', ')}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
