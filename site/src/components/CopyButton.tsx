import { useEffect, useRef, useState } from 'react';
import { CheckIcon, CopyIcon } from './Icons';

export interface CopyButtonProps {
  text: string;
  label?: string;
  copiedLabel?: string;
  variant?: 'light' | 'dark' | 'ghost';
  size?: 'sm' | 'md';
  showLabel?: boolean;
  className?: string;
  onCopy?: () => void;
  staticMotion?: boolean;
}

async function copyToClipboard(text: string): Promise<boolean> {
  if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Fall through to textarea fallback
    }
  }

  if (typeof document === 'undefined') {
    return false;
  }

  const textarea = document.createElement('textarea');
  textarea.value = text;
  textarea.setAttribute('readonly', '');
  textarea.style.position = 'fixed';
  textarea.style.opacity = '0';
  textarea.style.pointerEvents = 'none';
  document.body.appendChild(textarea);
  textarea.select();

  try {
    return document.execCommand('copy');
  } catch {
    return false;
  } finally {
    document.body.removeChild(textarea);
  }
}

export function CopyButton({
  text,
  label = 'Copy',
  copiedLabel = 'Copied',
  variant = 'light',
  size = 'md',
  showLabel = false,
  className = '',
  onCopy,
  staticMotion = false,
}: CopyButtonProps) {
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current);
      }
    };
  }, []);

  async function handleClick() {
    const ok = await copyToClipboard(text);
    if (!ok) return;

    setCopied(true);
    onCopy?.();

    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
    }
    timerRef.current = window.setTimeout(() => {
      setCopied(false);
      timerRef.current = null;
    }, 1800);
  }

  const iconSize = size === 'sm' ? 15 : 16;
  const classes = [
    'dg-copy-btn',
    `dg-copy-btn--${variant}`,
    size === 'sm' ? 'dg-copy-btn--sm' : '',
    showLabel ? '' : 'dg-copy-btn--icon-only',
    'pressable',
    className,
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <>
      <button
        type="button"
        className={classes}
        onClick={handleClick}
        aria-label={copied ? copiedLabel : label}
        title={copied ? copiedLabel : label}
        data-copied={copied ? 'true' : 'false'}
        data-static={staticMotion ? 'true' : 'false'}
      >
        <span
          className="icon-swap"
          style={{ width: iconSize, height: iconSize }}
          aria-hidden="true"
        >
          <span
            className="icon-swap__layer"
            data-active={copied ? 'false' : 'true'}
          >
            <CopyIcon size={iconSize} strokeWidth={1.75} />
          </span>
          <span
            className="icon-swap__layer"
            data-active={copied ? 'true' : 'false'}
          >
            <CheckIcon size={iconSize} strokeWidth={2} />
          </span>
        </span>
        {showLabel && (
          <span>{copied ? copiedLabel : label}</span>
        )}
      </button>
      <span className="sr-only" aria-live="polite">
        {copied ? `${copiedLabel} to clipboard` : ''}
      </span>
    </>
  );
}
