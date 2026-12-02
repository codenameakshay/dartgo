import { useEffect, useId, useState } from 'react';
import {
  ChevronRightIcon,
  CloseIcon,
  DartgoLogo,
  GitHubIcon,
  MenuIcon,
} from './Icons';

export interface HeaderNavItem {
  href: string;
  label: string;
}

export interface HeaderProps {
  repoUrl?: string;
  sdkLabel?: string;
  latestTag?: string;
  navItems?: readonly HeaderNavItem[];
}

const DEFAULT_NAV_ITEMS: readonly HeaderNavItem[] = [
  { href: '#benchmarks', label: 'Benchmarks' },
  { href: '#commands', label: 'Commands' },
  { href: '#releases', label: 'Releases' },
  { href: '#updates', label: 'Updates' },
];

export function Header({
  repoUrl = 'https://github.com/codenameakshay/dartgo',
  sdkLabel = 'Flutter 3.50.1 · Dart 3.14.0',
  latestTag,
  navItems = DEFAULT_NAV_ITEMS,
}: HeaderProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const drawerId = useId();

  useEffect(() => {
    if (!menuOpen) return;

    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setMenuOpen(false);
      }
    }

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [menuOpen]);

  return (
    <header className="dg-header">
      <div className="container dg-header__bar">
        <a href="#top" className="dg-header__brand">
          <DartgoLogo size={22} />
          <span className="dg-header__wordmark">dartgo</span>
          {latestTag && (
            <span className="badge badge--neutral">{latestTag}</span>
          )}
        </a>

        <nav className="dg-header__nav" aria-label="Primary navigation">
          {navItems.map((item) => (
            <a
              key={item.href}
              href={item.href}
              className="dg-header__nav-link"
            >
              {item.label}
            </a>
          ))}
        </nav>

        <div className="dg-header__actions">
          <span
            className="dg-header__sdk"
            title="Verified against pinned Flutter & Dart SDK"
          >
            <span className="dg-header__sdk-dot" aria-hidden="true" />
            <span>{sdkLabel}</span>
          </span>

          <a
            href={repoUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="btn btn--secondary btn--sm btn--has-leading-icon pressable dg-header__github"
          >
            <GitHubIcon size={16} strokeWidth={1.75} />
            <span>GitHub</span>
          </a>

          <button
            type="button"
            className="dg-header__menu-btn pressable"
            aria-expanded={menuOpen}
            aria-controls={drawerId}
            aria-label={menuOpen ? 'Close navigation menu' : 'Open navigation menu'}
            onClick={() => setMenuOpen((prev) => !prev)}
          >
            {menuOpen ? (
              <CloseIcon size={20} strokeWidth={1.75} />
            ) : (
              <MenuIcon size={20} strokeWidth={1.75} />
            )}
          </button>
        </div>
      </div>

      <div
        id={drawerId}
        className="dg-header__mobile-drawer"
        hidden={!menuOpen}
      >
        <nav aria-label="Mobile navigation">
          <ul className="dg-header__mobile-list">
            {navItems.map((item) => (
              <li key={item.href}>
                <a
                  href={item.href}
                  className="dg-header__mobile-link"
                  onClick={() => setMenuOpen(false)}
                >
                  <span>{item.label}</span>
                  <ChevronRightIcon size={16} strokeWidth={1.75} />
                </a>
              </li>
            ))}
          </ul>
        </nav>

        <div className="dg-header__mobile-meta">
          <span className="badge badge--neutral">{sdkLabel}</span>
          <a
            href={repoUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="btn btn--secondary btn--sm btn--has-leading-icon pressable"
            onClick={() => setMenuOpen(false)}
          >
            <GitHubIcon size={16} strokeWidth={1.75} />
            <span>GitHub</span>
          </a>
        </div>
      </div>
    </header>
  );
}
