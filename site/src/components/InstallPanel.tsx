import { useMemo, useState } from 'react';
import type { SupportedSdkInfo } from '../types/data';
import { CopyButton } from './CopyButton';
import { ShieldCheckIcon, TerminalIcon } from './Icons';
import { SegmentedControl, type SegmentedOption } from './SegmentedControl';

type InstallMethod = 'shell' | 'actions' | 'go';

const INSTALL_OPTIONS: readonly SegmentedOption<InstallMethod>[] = [
  { value: 'shell', label: 'Shell Script' },
  { value: 'actions', label: 'GitHub Actions' },
  { value: 'go', label: 'Go Install' },
];

export interface InstallPanelProps {
  latestTag: string;
  supportedSdk: SupportedSdkInfo;
}

export function InstallPanel({ latestTag, supportedSdk }: InstallPanelProps) {
  const [method, setMethod] = useState<InstallMethod>('shell');

  const snippets = useMemo<Record<InstallMethod, string>>(
    () => ({
      shell:
        'curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh',
      actions: [
        '- uses: subosito/flutter-action@v2',
        '  with:',
        `    flutter-version: ${supportedSdk.flutter}`,
        `- uses: codenameakshay/dartgo@${latestTag}`,
        '- run: dartgo format --output=none --set-exit-if-changed .',
        '- run: dartgo analyze',
        '- run: dartgo test',
      ].join('\n'),
      go: 'go install github.com/codenameakshay/dartgo/cmd/dartgo@latest',
    }),
    [latestTag, supportedSdk.flutter],
  );

  const activeSnippet = snippets[method];

  return (
    <div className="ink-band dg-install" aria-label="Install dartgo">
      <div className="dg-install__header">
        <div className="dg-install__label-group">
          <TerminalIcon
            size={16}
            strokeWidth={1.75}
            className="dg-install__icon"
          />
          <span className="dg-install__title">Install dartgo</span>
          <span className="dg-install__tag">{latestTag}</span>
        </div>

        <SegmentedControl
          ariaLabel="Select installation method"
          options={INSTALL_OPTIONS}
          value={method}
          onChange={setMethod}
          size="sm"
          className="dg-seg--dark"
        />
      </div>

      <div className="dg-install__body">
        <div className="dg-install__well">
          <pre className="dg-install__pre">
            <code>{activeSnippet}</code>
          </pre>
          <CopyButton
            text={activeSnippet}
            variant="dark"
            showLabel
            label="Copy"
            copiedLabel="Copied"
            className="dg-install__copy"
          />
        </div>

        <div className="dg-install__footer">
          <span className="dg-install__support">
            <ShieldCheckIcon
              size={15}
              strokeWidth={1.75}
              className="dg-install__support-icon"
            />
            <span>macOS &amp; Linux · arm64 &amp; x86-64 · SHA-256 verified</span>
          </span>
          <span className="dg-install__pin">
            Pin release: <code>DARTGO_VERSION={latestTag}</code>
          </span>
        </div>
      </div>
    </div>
  );
}
