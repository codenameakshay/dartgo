import { useId, useState } from 'react';
import type {
  CommandName,
  CommandSpec,
  GeneratedSiteData,
} from '../types/data';
import { CopyButton } from './CopyButton';
import {
  AlertTriangleIcon,
  ArrowUpRightIcon,
  CheckCircleIcon,
  ChevronDownIcon,
  CpuIcon,
  LayersIcon,
  ShieldCheckIcon,
  TerminalIcon,
} from './Icons';
import { SegmentedControl, type SegmentedOption } from './SegmentedControl';
import './CommandsSection.css';

export interface CommandsSectionProps {
  commands: GeneratedSiteData['commands'];
  supportedSdk: GeneratedSiteData['supportedSdk'];
  latestTag?: string;
  repoUrl: string;
}

const COMMAND_ORDER: readonly CommandName[] = ['test', 'analyze', 'format'];

const COMMAND_TAB_BADGES: Record<CommandName, string> = {
  test: '60-file chunks',
  analyze: '252/255 lints',
  format: '3,177 fixtures',
};

interface PipelineNode {
  title: string;
  sub: string;
}

interface PipelineSpec {
  title: string;
  desc: string;
  stockLabel: string;
  stockNote: string;
  stockNodes: readonly [PipelineNode, PipelineNode, PipelineNode, PipelineNode];
  dartgoLabel: string;
  dartgoNote: string;
  dartgoNodes: readonly [PipelineNode, PipelineNode, PipelineNode, PipelineNode];
  handoffText: string;
}

const PIPELINE_SPECS: Record<CommandName, PipelineSpec> = {
  test: {
    title: 'dartgo test vs stock flutter test pipeline',
    desc: 'Comparison showing stock flutter test launching one engine per file versus dartgo test compiling 60-file chunks with a resident frontend_server and executing across pooled flutter_tester workers, with safe hand-off for unsupported flags or SDKs.',
    stockLabel: 'STOCK FLUTTER TEST',
    stockNote: '1 engine startup per file',
    stockNodes: [
      { title: 'Pub & asset build', sub: 'Dart tool startup' },
      { title: 'Per-file compile', sub: 'Individual kernel loads' },
      { title: '1 tester / file', sub: 'Repeated VM boot' },
      { title: 'Test reporter', sub: 'stdout + exit code' },
    ],
    dartgoLabel: 'DARTGO TEST (NATIVE PATH)',
    dartgoNote: 'Reuses resident compiler & tester pool',
    dartgoNodes: [
      { title: 'Preflight & Go assets', sub: 'Flags, pub, impellerc' },
      { title: '60-file chunk compile', sub: 'Resident frontend_server' },
      { title: '-j pooled testers', sub: 'Long-lived (≤20 / proc)' },
      { title: 'Merged reporter', sub: 'Exact parity output' },
    ],
    handoffText:
      'Hand-off: --coverage, integration tests, unsupported yaml, or an SDK outside 3.14.0–3.14.4 → flutter test',
  },
  analyze: {
    title: 'dartgo analyze vs stock flutter analyze pipeline',
    desc: 'Comparison showing stock flutter analyze booting the Dart analysis server versus dartgo analyze running a single-process parallel Go package graph with 252 of 255 SDK lint rules, with safe hand-off for plugins or SDKs outside 3.14.0–3.14.4.',
    stockLabel: 'STOCK FLUTTER ANALYZE',
    stockNote: 'Cold CI pays Dart Analysis Server startup',
    stockNodes: [
      { title: 'Dart VM boot', sub: 'Tool wrapper + pub' },
      { title: 'Analysis Server', sub: 'Populates ~/.dartServer' },
      { title: 'Resolve & lint', sub: 'IPC diagnostic stream' },
      { title: 'Diagnostics', sub: 'stdout + exit code' },
    ],
    dartgoLabel: 'DARTGO ANALYZE (NATIVE PATH)',
    dartgoNote: 'Zero analysis server startup',
    dartgoNodes: [
      { title: 'Preflight & options', sub: 'YAML + package_config' },
      { title: 'Parallel Go graph', sub: 'Single-process parse' },
      { title: '3.14 Type + Lints', sub: '252/255 SDK rules' },
      { title: 'Byte-identical', sub: 'Sorted diagnostics' },
    ],
    handoffText:
      'Hand-off: 3 internal lints, plugins:, experiments, or an SDK outside 3.14.0–3.14.4 → flutter analyze',
  },
  format: {
    title: 'dartgo format vs stock dart format pipeline',
    desc: 'Comparison showing stock dart format inside the Dart VM versus dartgo format running an all-core Go port of dart_style 3.1.14 for tall-style files with atomic replacement and batched delegation for pre-3.7 short-style files.',
    stockLabel: 'STOCK DART FORMAT',
    stockNote: 'Dart VM startup + single-process parse',
    stockNodes: [
      { title: 'Dart VM boot', sub: 'dart_style 3.1.14' },
      { title: 'Parse & solve', sub: 'Tall or short style' },
      { title: 'Format buffer', sub: 'Selection tracking' },
      { title: 'Write / summary', sub: 'stdout + exit code' },
    ],
    dartgoLabel: 'DARTGO FORMAT (NATIVE PATH)',
    dartgoNote: 'All-core tall-style Go port (3.4–4.7× faster)',
    dartgoNodes: [
      { title: 'SDK & config scan', sub: 'page_width & @dart' },
      { title: 'All-core Go workers', sub: 'dart_style 3.1.14 tall' },
      { title: 'Atomic file replace', sub: 'UTF-16 selection parity' },
      { title: 'Byte-identical', sub: '3,177 / 3,177 fixtures' },
    ],
    handoffText:
      'Hand-off: short-style (<3.7), --summary=profile, or an SDK outside 3.14.0–3.14.4 → dart format',
  },
};

const NODE_LAYOUT = [
  { x: 12, width: 182, cx: 103 },
  { x: 218, width: 198, cx: 317 },
  { x: 440, width: 192, cx: 536 },
  { x: 656, width: 172, cx: 742 },
] as const;

const EDGE_LAYOUT = [
  { x1: 194, x2: 216 },
  { x1: 416, x2: 438 },
  { x1: 632, x2: 654 },
] as const;

function ArchitectureDiagram({ commandId }: { commandId: CommandName }) {
  const titleId = useId();
  const descId = useId();
  const spec = PIPELINE_SPECS[commandId];
  const slateMarker = `dg-arrow-slate-${commandId}`;
  const cobaltMarker = `dg-arrow-cobalt-${commandId}`;
  const handoffMarker = `dg-arrow-handoff-${commandId}`;

  return (
    <figure className="dg-arch-figure">
      <svg
        className="dg-arch-svg"
        viewBox="0 0 840 272"
        role="img"
        aria-labelledby={`${titleId} ${descId}`}
      >
        <title id={titleId}>{spec.title}</title>
        <desc id={descId}>{spec.desc}</desc>

        <defs>
          <marker
            id={slateMarker}
            viewBox="0 0 8 8"
            refX="7"
            refY="4"
            markerWidth="6"
            markerHeight="6"
            orient="auto-start-reverse"
          >
            <path d="M 0 1 L 7 4 L 0 7 z" fill="var(--stock-slate)" />
          </marker>
          <marker
            id={cobaltMarker}
            viewBox="0 0 8 8"
            refX="7"
            refY="4"
            markerWidth="6"
            markerHeight="6"
            orient="auto-start-reverse"
          >
            <path d="M 0 1 L 7 4 L 0 7 z" fill="var(--cobalt)" />
          </marker>
          <marker
            id={handoffMarker}
            viewBox="0 0 8 8"
            refX="7"
            refY="4"
            markerWidth="6"
            markerHeight="6"
            orient="auto-start-reverse"
          >
            <path d="M 0 1 L 7 4 L 0 7 z" fill="var(--handoff)" />
          </marker>
        </defs>

        {/* Stock Pipeline */}
        <text x="12" y="20" className="dg-arch-svg__track-label">
          {spec.stockLabel}
        </text>
        <text
          x="828"
          y="20"
          textAnchor="end"
          className="dg-arch-svg__track-note"
        >
          {spec.stockNote}
        </text>

        {spec.stockNodes.map((node, idx) => {
          const pos = NODE_LAYOUT[idx];
          return (
            <g key={`stock-${node.title}`}>
              <rect
                x={pos.x}
                y="32"
                width={pos.width}
                height="56"
                rx="6"
                className="dg-arch-svg__box dg-arch-svg__box--stock"
              />
              <text
                x={pos.cx}
                y="55"
                textAnchor="middle"
                className="dg-arch-svg__title"
              >
                {node.title}
              </text>
              <text
                x={pos.cx}
                y="74"
                textAnchor="middle"
                className="dg-arch-svg__sub"
              >
                {node.sub}
              </text>
            </g>
          );
        })}

        {EDGE_LAYOUT.map((edge) => (
          <line
            key={`stock-edge-${edge.x1}`}
            x1={edge.x1}
            y1="60"
            x2={edge.x2}
            y2="60"
            className="dg-arch-svg__edge dg-arch-svg__edge--stock"
            markerEnd={`url(#${slateMarker})`}
          />
        ))}

        {/* Separator */}
        <line
          x1="12"
          y1="106"
          x2="828"
          y2="106"
          className="dg-arch-svg__divider"
        />

        {/* dartgo Pipeline */}
        <text
          x="12"
          y="126"
          className="dg-arch-svg__track-label dg-arch-svg__track-label--cobalt"
        >
          {spec.dartgoLabel}
        </text>
        <text
          x="828"
          y="126"
          textAnchor="end"
          className="dg-arch-svg__track-note dg-arch-svg__track-note--faster"
        >
          {spec.dartgoNote}
        </text>

        {spec.dartgoNodes.map((node, idx) => {
          const pos = NODE_LAYOUT[idx];
          const boxTone =
            idx === 3 ? 'dg-arch-svg__box--faster' : 'dg-arch-svg__box--cobalt';
          return (
            <g key={`dartgo-${node.title}`}>
              <rect
                x={pos.x}
                y="136"
                width={pos.width}
                height="58"
                rx="6"
                className={`dg-arch-svg__box ${boxTone}`}
              />
              <text
                x={pos.cx}
                y="160"
                textAnchor="middle"
                className="dg-arch-svg__title"
              >
                {node.title}
              </text>
              <text
                x={pos.cx}
                y="179"
                textAnchor="middle"
                className="dg-arch-svg__sub"
              >
                {node.sub}
              </text>
            </g>
          );
        })}

        {EDGE_LAYOUT.map((edge) => (
          <line
            key={`dartgo-edge-${edge.x1}`}
            x1={edge.x1}
            y1="165"
            x2={edge.x2}
            y2="165"
            className="dg-arch-svg__edge dg-arch-svg__edge--cobalt"
            markerEnd={`url(#${cobaltMarker})`}
          />
        ))}

        {/* Hand-off branch */}
        <polyline
          points="103,194 103,235 216,235"
          fill="none"
          className="dg-arch-svg__edge dg-arch-svg__edge--handoff"
          markerEnd={`url(#${handoffMarker})`}
        />
        <rect
          x="218"
          y="214"
          width="610"
          height="42"
          rx="6"
          className="dg-arch-svg__box dg-arch-svg__box--handoff"
        />
        <text x="234" y="239" className="dg-arch-svg__handoff-text">
          {spec.handoffText}
        </text>
      </svg>
    </figure>
  );
}

export function CommandsSection({
  commands,
  supportedSdk,
  latestTag = 'v0.5.0',
  repoUrl,
}: CommandsSectionProps) {
  const [activeId, setActiveId] = useState<CommandName>('test');
  const [showAllFlags, setShowAllFlags] = useState(false);

  const orderedCommands = COMMAND_ORDER.map((id) =>
    commands.find((cmd) => cmd.id === id),
  ).filter((cmd): cmd is CommandSpec => Boolean(cmd));

  const active =
    orderedCommands.find((cmd) => cmd.id === activeId) ?? orderedCommands[0];

  if (!active) {
    return null;
  }

  const segmentOptions: SegmentedOption<CommandName>[] = orderedCommands.map(
    (cmd) => ({
      value: cmd.id,
      label: `dartgo ${cmd.id}`,
      badge: COMMAND_TAB_BADGES[cmd.id],
    }),
  );

  const visibleFlags = showAllFlags ? active.flags : active.flags.slice(0, 6);
  const hiddenFlagCount = Math.max(0, active.flags.length - 6);

  return (
    <section id="commands" className="section section--well">
      <div className="container">
        <header className="section-header section-header--split">
          <div>
            <h2 className="section-title">
              How dartgo works and when it hands off
            </h2>
            <p className="section-lead">
              Each command runs the fast path in Go and delegates unsupported
              flags, plugins, or SDK versions straight to stock Flutter or Dart
              with identical output and exit codes.
            </p>
          </div>

          <SegmentedControl
            options={segmentOptions}
            value={active.id}
            onChange={(next) => {
              setActiveId(next);
              setShowAllFlags(false);
            }}
            ariaLabel="Select dartgo command architecture"
          />
        </header>

        <div
          key={active.id}
          className="dg-cmd-grid panel-enter"
          role="tabpanel"
          aria-label={`dartgo ${active.id} architecture`}
        >
          {/* Left Primary Column: Summary, Geometric Diagram, Examples */}
          <div className="dg-cmd-main">
            <article className="sheet dg-cmd-overview">
              <div className="dg-cmd-overview__top">
                <div className="dg-cmd-overview__titles">
                  <h3 className="dg-cmd-overview__cmd mono">
                    {active.command}
                  </h3>
                  <span className="badge badge--neutral">
                    Replaces <code>{active.replaces}</code>
                  </span>
                </div>
                <a
                  href={`${repoUrl}/blob/main/${active.docPath}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="btn btn--secondary btn--sm btn--has-trailing-icon pressable"
                >
                  <span>{active.docPath}</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </div>

              <p className="dg-cmd-overview__tagline">{active.tagline}</p>
              <p className="dg-cmd-overview__why">{active.whyFaster}</p>

              <div className="dg-cmd-sdk-note">
                <ShieldCheckIcon size={16} strokeWidth={1.75} />
                <span>{active.sdkRequirement}</span>
              </div>
            </article>

            <article className="sheet dg-cmd-diagram-card">
              <div className="dg-cmd-panel-head">
                <div className="dg-cmd-panel-title-wrap">
                  <LayersIcon size={17} strokeWidth={1.75} />
                  <h4 className="dg-cmd-panel-title">
                    Execution pipeline comparison
                  </h4>
                </div>
                <div className="dg-arch-legend" aria-hidden="true">
                  <span className="dg-arch-legend__item">
                    <span className="dg-arch-legend__swatch dg-arch-legend__swatch--stock" />
                    Stock
                  </span>
                  <span className="dg-arch-legend__item">
                    <span className="dg-arch-legend__swatch dg-arch-legend__swatch--cobalt" />
                    dartgo native
                  </span>
                  <span className="dg-arch-legend__item">
                    <span className="dg-arch-legend__swatch dg-arch-legend__swatch--handoff" />
                    Safe hand-off
                  </span>
                </div>
              </div>

              <ArchitectureDiagram commandId={active.id} />
            </article>

            <div className="ink-band dg-cmd-examples">
              <div className="ink-band__header">
                <span className="dg-cmd-examples__title">
                  <TerminalIcon size={15} strokeWidth={1.75} />
                  <span>Drop-in CLI invocations</span>
                </span>
                <span className="badge dg-cmd-examples__badge">
                  Drop-in argv
                </span>
              </div>
              <div className="ink-band__body">
                <ul className="dg-cmd-examples__list">
                  {active.examples.map((example) => (
                    <li key={example} className="dg-cmd-examples__row">
                      <code className="dg-cmd-examples__code">
                        <span className="dg-cmd-examples__prompt">$</span>{' '}
                        {example}
                      </code>
                      <CopyButton
                        text={example}
                        label={`Copy ${example}`}
                        variant="dark"
                        size="sm"
                      />
                    </li>
                  ))}
                </ul>
              </div>
            </div>

            <article className="sheet dg-cmd-flags">
              <div className="dg-cmd-panel-head">
                <div className="dg-cmd-panel-title-wrap">
                  <CpuIcon size={17} strokeWidth={1.75} />
                  <h4 className="dg-cmd-panel-title">
                    Supported flags &amp; options
                  </h4>
                  <span className="badge badge--neutral tabular-nums">
                    {active.flags.length}
                  </span>
                </div>
                {hiddenFlagCount > 0 && (
                  <button
                    type="button"
                    className="btn btn--secondary btn--sm btn--has-trailing-icon pressable"
                    aria-expanded={showAllFlags}
                    onClick={() => setShowAllFlags((prev) => !prev)}
                  >
                    <span>
                      {showAllFlags
                        ? 'Show fewer'
                        : `Show all ${active.flags.length}`}
                    </span>
                    <ChevronDownIcon
                      size={14}
                      strokeWidth={1.75}
                      className={
                        showAllFlags
                          ? 'dg-chevron dg-chevron--open'
                          : 'dg-chevron'
                      }
                    />
                  </button>
                )}
              </div>

              <div className="dg-table-wrap">
                <table className="dg-flags-table">
                  <thead>
                    <tr>
                      <th scope="col">Flag / Input</th>
                      <th scope="col">Native behavior</th>
                    </tr>
                  </thead>
                  <tbody>
                    {visibleFlags.map((item) => (
                      <tr key={item.flag}>
                        <td className="dg-flags-table__flag">
                          <code>{item.flag}</code>
                        </td>
                        <td className="dg-flags-table__notes">{item.notes}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </article>
          </div>

          {/* Right Secondary Column: Highlights, Verification Parity, Hand-offs & Differences */}
          <aside className="dg-cmd-side">
            <article className="sheet dg-cmd-highlights">
              <h4 className="dg-cmd-panel-title">Architecture highlights</h4>
              <dl className="dg-highlights-grid">
                {active.highlights.map((hl) => (
                  <div key={hl.label} className="dg-highlights-grid__cell">
                    <dt>{hl.label}</dt>
                    <dd className="tabular-nums">{hl.value}</dd>
                  </div>
                ))}
              </dl>
            </article>

            <article className="sheet dg-cmd-verify">
              <div className="dg-cmd-panel-head">
                <div className="dg-cmd-panel-title-wrap">
                  <CheckCircleIcon size={17} strokeWidth={1.75} />
                  <h4 className="dg-cmd-panel-title">
                    Oracle &amp; gate verification
                  </h4>
                </div>
              </div>
              <ul className="dg-verify-list">
                {active.verificationChecks.map((check) => (
                  <li key={check.label} className="dg-verify-list__item">
                    <div className="dg-verify-list__top">
                      <strong>{check.label}</strong>
                      {check.command && (
                        <code className="dg-verify-list__cmd">
                          {check.command}
                        </code>
                      )}
                    </div>
                    <p className="tabular-nums">{check.detail}</p>
                  </li>
                ))}
              </ul>
            </article>

            <article className="sheet dg-cmd-handoff">
              <div className="dg-cmd-panel-head">
                <div className="dg-cmd-panel-title-wrap">
                  <AlertTriangleIcon size={17} strokeWidth={1.75} />
                  <h4 className="dg-cmd-panel-title">
                    Automatic hand-off rules
                  </h4>
                </div>
                <span className="badge badge--handoff">Exit-code safe</span>
              </div>

              <div className="dg-handoff-stderr">
                <div className="dg-handoff-stderr__bar">
                  <span className="dg-handoff-stderr__label">
                    Verbatim stderr line on hand-off
                  </span>
                  <CopyButton
                    text={active.handoffExample}
                    label="Copy hand-off stderr line"
                    variant="dark"
                    size="sm"
                  />
                </div>
                <pre className="dg-handoff-stderr__pre">
                  <code>{active.handoffExample}</code>
                </pre>
              </div>

              <ul className="dg-bullet-list">
                {active.handoffTriggers.map((trigger) => (
                  <li key={trigger}>{trigger}</li>
                ))}
              </ul>
            </article>

            <article className="sheet dg-cmd-diffs">
              <h4 className="dg-cmd-panel-title">Known differences</h4>
              <ul className="dg-bullet-list dg-bullet-list--muted">
                {active.knownDifferences.map((diff) => (
                  <li key={diff}>{diff}</li>
                ))}
              </ul>
            </article>
          </aside>
        </div>

        {/* SDK Version Pin Matrix */}
        <article className="sheet dg-sdk-matrix">
          <div className="dg-sdk-matrix__header">
            <div>
              <h3 className="dg-sdk-matrix__title">SDK Version Pin Matrix</h3>
              <p className="dg-sdk-matrix__sub">
                {supportedSdk.unsupportedNote} Source builds require Go{' '}
                <span className="tabular-nums">{supportedSdk.goMin}</span>.
              </p>
            </div>
            <div className="dg-sdk-matrix__platforms">
              {supportedSdk.platforms.map((platform) => (
                <span key={platform} className="badge badge--neutral">
                  {platform}
                </span>
              ))}
            </div>
          </div>

          <div className="dg-table-wrap">
            <table className="dg-sdk-table">
              <thead>
                <tr>
                  <th scope="col">dartgo Release</th>
                  <th scope="col">Flutter SDK</th>
                  <th scope="col">Dart SDK</th>
                  <th scope="col">Formatter Pin</th>
                  <th scope="col">Execution Behavior</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td className="tabular-nums">
                    <span className="badge badge--faster">{latestTag} · Latest</span>
                  </td>
                  <td className="mono tabular-nums">
                    {supportedSdk.flutterRange ?? supportedSdk.flutter}
                  </td>
                  <td className="mono tabular-nums">
                    {supportedSdk.dartRange ?? supportedSdk.dart}
                  </td>
                  <td className="mono tabular-nums">
                    dart_style {supportedSdk.dartStyle}
                  </td>
                  <td>
                    Native Go fast path for <code>test</code>,{' '}
                    <code>analyze</code>, and <code>format</code> (
                    <code>v0.2.0</code>–<code>v0.5.2</code> targeted Flutter{' '}
                    <code>3.50.1</code> / Dart <code>3.14.0</code>)
                  </td>
                </tr>
                <tr>
                  <td className="tabular-nums">
                    <a href="#releases" className="dg-sdk-table__link">
                      <span className="badge badge--neutral">
                        {supportedSdk.previousReleaseFor347}
                      </span>
                    </a>
                  </td>
                  <td className="mono tabular-nums">3.47.8–3.47.9</td>
                  <td className="mono tabular-nums">3.13.7</td>
                  <td className="mono tabular-nums">dart_style 3.1.x</td>
                  <td>
                    Native fast path for Flutter 3.47 series (
                    <code>v0.1.0</code>–<code>v0.1.3</code>)
                  </td>
                </tr>
                <tr>
                  <td>
                    <span className="badge badge--handoff">Any other SDK</span>
                  </td>
                  <td className="mono">Any version</td>
                  <td className="mono">Any version</td>
                  <td className="mono">Stock SDK</td>
                  <td>
                    Automatic safe hand-off to <code>flutter</code> /{' '}
                    <code>dart</code> with identical stdout &amp; exit codes
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </article>
      </div>
    </section>
  );
}
