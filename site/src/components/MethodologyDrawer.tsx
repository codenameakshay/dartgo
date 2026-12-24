import { useId, useState } from 'react';
import type { BenchmarkDataset } from '../types/data';
import { CopyButton } from './CopyButton';
import { ChevronDownIcon, CpuIcon, ExternalLinkIcon } from './Icons';

export interface MethodologyDrawerProps {
  dataset: BenchmarkDataset;
  repoUrl: string;
  defaultOpen?: boolean;
}

export function MethodologyDrawer({
  dataset,
  repoUrl,
  defaultOpen = false,
}: MethodologyDrawerProps) {
  const [open, setOpen] = useState(defaultOpen);
  const contentId = useId();
  const { machine, methodology } = dataset;

  const docsUrl = `${repoUrl}/blob/main/docs/benchmarks.md`;
  const rawFiles = [dataset.sourceFile, dataset.editSourceFile].filter((file) => file !== undefined);

  return (
    <div className="sheet bm-method" id="benchmark-methodology">
      <button
        type="button"
        className="bm-method__trigger"
        aria-expanded={open}
        aria-controls={contentId}
        onClick={() => setOpen((prev) => !prev)}
      >
        <div className="bm-method__trigger-left">
          <CpuIcon size={18} strokeWidth={1.75} />
          <div>
            <div className="bm-method__title">
              Hardware, benchmark protocol &amp; reproduction script
            </div>
            <div className="bm-method__summary">
              {machine.vcpus} vCPU ({machine.cpu}) · {machine.ramGiB} GiB RAM ·{' '}
              {machine.os} · Flutter {dataset.sdkTarget.flutter} / Dart{' '}
              {dataset.sdkTarget.dart}
            </div>
          </div>
        </div>
        <ChevronDownIcon
          size={18}
          strokeWidth={1.75}
          className="bm-method__chevron"
        />
      </button>

      {open && (
        <div id={contentId} className="bm-method__body panel-enter">
          <div className="bm-method__grid">
            <div>
              <h3 className="bm-method__subhead">VM &amp; Toolchain Fingerprint</h3>
              <dl className="bm-kv-list">
                <dt>OS / Kernel</dt>
                <dd>
                  {machine.os} · {machine.kernel}
                </dd>
                <dt>CPU / Cores</dt>
                <dd>
                  {machine.cpu} ({machine.vcpus} vCPUs)
                </dd>
                <dt>Memory / Swap</dt>
                <dd>
                  {machine.ramGiB} GiB ({machine.ramKiB.toLocaleString('en-US')} KiB) ·{' '}
                  {machine.swap} swap
                </dd>
                <dt>SDK Target</dt>
                <dd>
                  Flutter {dataset.sdkTarget.flutter} · Dart {dataset.sdkTarget.dart}
                  {dataset.sdkTarget.dartStyle
                    ? ` · dart_style ${dataset.sdkTarget.dartStyle}`
                    : ''}
                </dd>
                <dt>Go Toolchain</dt>
                <dd>go {machine.goVersion}</dd>
                {machine.flutterSha && (
                  <>
                    <dt>Flutter SHA</dt>
                    <dd>{machine.flutterSha}</dd>
                  </>
                )}
                {machine.engineSha && (
                  <>
                    <dt>Engine SHA</dt>
                    <dd>{machine.engineSha}</dd>
                  </>
                )}
                {machine.dartgoVersionOutput && (
                  <>
                    <dt>Binary Version</dt>
                    <dd>{machine.dartgoVersionOutput}</dd>
                  </>
                )}
                {machine.binarySha256 && (
                  <>
                    <dt>Binary SHA-256</dt>
                    <dd>{machine.binarySha256}</dd>
                  </>
                )}
              </dl>
            </div>

            <div>
              <h3 className="bm-method__subhead">Measurement Protocol</h3>
              <div className="bm-protocol-list">
                <div className="bm-protocol-item">
                  <strong>Harness:</strong> {methodology.summary}
                </div>
                <div className="bm-protocol-item">
                  <strong>Format:</strong> {methodology.formatProtocol}
                </div>
                <div className="bm-protocol-item">
                  <strong>Analyze:</strong> {methodology.analyzeProtocol}
                </div>
                <div className="bm-protocol-item">
                  <strong>Test:</strong> {methodology.testProtocol}
                </div>
              </div>

              {methodology.caveats.length > 0 && (
                <div style={{ marginTop: 'var(--space-3)' }}>
                  <h3 className="bm-method__subhead">Caveats &amp; Notes</h3>
                  <ul className="bm-caveats">
                    {methodology.caveats.map((caveat, i) => (
                      <li key={i}>{caveat}</li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          </div>

          <div>
            <h3 className="bm-method__subhead">Reproduce Locally</h3>
            <div className="ink-band">
              <div className="ink-band__header">
                <span
                  className="mono"
                  style={{
                    fontSize: '0.75rem',
                    color: 'var(--ink-on-dark-secondary)',
                  }}
                >
                  tool/bench-public.sh ({dataset.tag})
                </span>
                <CopyButton
                  text={methodology.reproduceSnippet}
                  label="Copy script"
                  variant="dark"
                  size="sm"
                  showLabel
                />
              </div>
              <div className="ink-band__body">
                <pre className="bm-repro-pre">
                  <code>{methodology.reproduceSnippet}</code>
                </pre>
              </div>
            </div>
          </div>

          <div className="bm-method__links">
            <a
              href={docsUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="btn btn--secondary btn--sm pressable"
            >
              <span>Read docs/benchmarks.md</span>
              <ExternalLinkIcon size={14} strokeWidth={1.75} />
            </a>
            {rawFiles.map((file) => (
              <a
                key={file}
                href={`${repoUrl}/blob/main/${file}`}
                target="_blank"
                rel="noopener noreferrer"
                className="btn btn--secondary btn--sm pressable"
              >
                <span>Raw {file.split('/').pop()}</span>
                <ExternalLinkIcon size={14} strokeWidth={1.75} />
              </a>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
