import { ArrowUpRightIcon, DartgoLogo } from './Icons';

export interface FooterProps {
  repoUrl?: string;
  sdkLabel?: string;
  latestTag?: string;
}

export function Footer({
  repoUrl = 'https://github.com/codenameakshay/dartgo',
  sdkLabel = 'Flutter 3.50.1 · Dart 3.14.0',
  latestTag = 'v0.3.0',
}: FooterProps) {
  return (
    <footer className="dg-footer">
      <div className="container">
        <div className="dg-footer__grid">
          <div>
            <a href="#top" className="dg-footer__brand">
              <DartgoLogo size={20} />
              <span>dartgo</span>
            </a>
            <p className="dg-footer__summary">
              Faster drop-in Go replacement for <code>flutter test</code>,{' '}
              <code>flutter analyze</code>, and <code>dart format</code>. Built
              for drop-in CI parity with deterministic hand-off to stock tools.
            </p>
            <p className="dg-footer__sdk">
              Verified target: {sdkLabel} · Latest release {latestTag}
            </p>
          </div>

          <div>
            <h3 className="dg-footer__col-title">Documentation</h3>
            <ul className="dg-footer__links">
              <li>
                <a
                  href={`${repoUrl}/blob/main/docs/test.md`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>docs/test.md</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
              <li>
                <a
                  href={`${repoUrl}/blob/main/docs/analyze.md`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>docs/analyze.md</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
              <li>
                <a
                  href={`${repoUrl}/blob/main/docs/format.md`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>docs/format.md</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
              <li>
                <a
                  href={`${repoUrl}/blob/main/docs/benchmarks.md`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>docs/benchmarks.md</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
            </ul>
          </div>

          <div>
            <h3 className="dg-footer__col-title">Repository</h3>
            <ul className="dg-footer__links">
              <li>
                <a
                  href={repoUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>Source Code</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
              <li>
                <a
                  href={`${repoUrl}/releases`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>Releases</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
              <li>
                <a
                  href={`${repoUrl}/blob/main/action.yml`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>GitHub Action</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
              <li>
                <a
                  href={`${repoUrl}/issues`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>Issues</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
            </ul>
          </div>

          <div>
            <h3 className="dg-footer__col-title">Licensing &amp; Notices</h3>
            <ul className="dg-footer__links">
              <li>
                <a
                  href={`${repoUrl}/blob/main/LICENSE`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>BSD-3-Clause License</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
              <li>
                <a
                  href={`${repoUrl}/blob/main/THIRD_PARTY_NOTICES`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="dg-footer__link"
                >
                  <span>THIRD_PARTY_NOTICES</span>
                  <ArrowUpRightIcon size={14} strokeWidth={1.75} />
                </a>
              </li>
            </ul>
          </div>
        </div>

        <div className="dg-footer__bottom">
          <span>
            Copyright &copy; 2026 the dartgo authors. Released under the
            BSD-3-Clause license.
          </span>
          <span>
            Ports diagnostic, parser, and formatter logic from the Dart SDK and
            dart_style.
          </span>
        </div>
      </div>
    </footer>
  );
}
