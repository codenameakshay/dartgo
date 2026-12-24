import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
} from 'react';

export interface SegmentedOption<T extends string> {
  value: T;
  label: string;
  badge?: string | number;
  disabled?: boolean;
}

export interface SegmentedControlProps<T extends string> {
  options: readonly SegmentedOption<T>[];
  value: T;
  onChange: (value: T) => void;
  ariaLabel: string;
  size?: 'sm' | 'md';
  fullWidth?: boolean;
  className?: string;
}

const INDICATOR_BASE_WIDTH = 120;

export function SegmentedControl<T extends string>({
  options,
  value,
  onChange,
  ariaLabel,
  size = 'md',
  fullWidth = false,
  className = '',
}: SegmentedControlProps<T>) {
  const trackRef = useRef<HTMLDivElement | null>(null);
  const indicatorRef = useRef<HTMLSpanElement | null>(null);
  const buttonRefs = useRef<Map<T, HTMLButtonElement>>(new Map());
  const [ready, setReady] = useState(false);
  const readyRef = useRef(false);
  const hasAnimatedMount = useRef(false);

  const syncIndicator = useCallback(
    (animate: boolean) => {
      const indicator = indicatorRef.current;
      const activeButton = buttonRefs.current.get(value);
      if (!indicator || !activeButton) return;

      // Track inner origin is offset by the track's 4px left padding
      const trackPaddingLeft = 4;
      const offsetX = activeButton.offsetLeft - trackPaddingLeft;
      const scaleX = activeButton.offsetWidth / INDICATOR_BASE_WIDTH;

      indicator.setAttribute('data-animate', animate ? 'true' : 'false');
      indicator.style.transform = `translateX(${offsetX}px) scaleX(${scaleX})`;

      if (!readyRef.current) {
        readyRef.current = true;
        setReady(true);
      }
    },
    [value],
  );

  useLayoutEffect(() => {
    const animate = hasAnimatedMount.current;
    syncIndicator(animate);
    hasAnimatedMount.current = true;

    // On phones the track scrolls: keep the selected option in view.
    const track = trackRef.current;
    const button = buttonRefs.current.get(value);
    if (!track || !button) return;
    const end = button.offsetLeft + button.offsetWidth;
    if (button.offsetLeft < track.scrollLeft) {
      track.scrollLeft = button.offsetLeft - 4;
    } else if (end > track.scrollLeft + track.clientWidth) {
      track.scrollLeft = end + 4 - track.clientWidth;
    }
  }, [syncIndicator, options, value]);

  useEffect(() => {
    const track = trackRef.current;
    let cancelled = false;

    if (typeof document !== 'undefined' && 'fonts' in document) {
      document.fonts.ready.then(() => {
        if (!cancelled) syncIndicator(false);
      });
    }

    if (!track || typeof ResizeObserver === 'undefined') {
      return () => {
        cancelled = true;
      };
    }

    const observer = new ResizeObserver(() => {
      syncIndicator(false);
    });
    observer.observe(track);
    return () => {
      cancelled = true;
      observer.disconnect();
    };
  }, [syncIndicator]);

  function handleKeyDown(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    const enabledIndices = options
      .map((opt, idx) => (opt.disabled ? -1 : idx))
      .filter((idx) => idx !== -1);

    if (enabledIndices.length === 0) return;

    const currentPos = enabledIndices.indexOf(index);
    let nextIndex: number | undefined;

    if (event.key === 'ArrowRight' || event.key === 'ArrowDown') {
      event.preventDefault();
      nextIndex = enabledIndices[(currentPos + 1) % enabledIndices.length];
    } else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') {
      event.preventDefault();
      nextIndex =
        enabledIndices[
          (currentPos - 1 + enabledIndices.length) % enabledIndices.length
        ];
    } else if (event.key === 'Home') {
      event.preventDefault();
      nextIndex = enabledIndices[0];
    } else if (event.key === 'End') {
      event.preventDefault();
      nextIndex = enabledIndices[enabledIndices.length - 1];
    }

    if (nextIndex !== undefined) {
      const nextOption = options[nextIndex];
      if (nextOption) {
        onChange(nextOption.value);
        buttonRefs.current.get(nextOption.value)?.focus();
      }
    }
  }

  const classes = [
    'dg-seg',
    size === 'sm' ? 'dg-seg--sm' : '',
    fullWidth ? 'dg-seg--full' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <div
      ref={trackRef}
      role="tablist"
      aria-label={ariaLabel}
      className={classes}
    >
      <span
        ref={indicatorRef}
        className="dg-seg__indicator"
        data-ready={ready ? 'true' : 'false'}
        data-animate="false"
        aria-hidden="true"
      />
      {options.map((option, index) => {
        const selected = option.value === value;
        return (
          <button
            key={option.value}
            ref={(el) => {
              if (el) {
                buttonRefs.current.set(option.value, el);
              } else {
                buttonRefs.current.delete(option.value);
              }
            }}
            type="button"
            role="tab"
            aria-selected={selected}
            tabIndex={selected ? 0 : -1}
            disabled={option.disabled}
            className="dg-seg__btn"
            onClick={() => {
              if (!option.disabled && option.value !== value) {
                onChange(option.value);
              }
            }}
            onKeyDown={(event) => handleKeyDown(event, index)}
          >
            <span>{option.label}</span>
            {option.badge !== undefined && (
              <span className="dg-seg__badge">{option.badge}</span>
            )}
          </button>
        );
      })}
    </div>
  );
}
