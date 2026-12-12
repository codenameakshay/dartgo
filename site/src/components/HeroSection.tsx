import type { GeneratedSiteData } from '../types/data';
import { ChronometerReplay } from './ChronometerReplay';
import { CheckCircleIcon, CpuIcon, TerminalIcon } from './Icons';
import { InstallPanel } from './InstallPanel';
import './HeroSection.css';

export function HeroSection({ data }: { data: GeneratedSiteData }) {
  const latestDataset = data.benchmarks.v050;

  return (
    <section id="top" className="section section--hero">
      <div className="container">
        <div className="dg-hero__grid">
          <div className="dg-hero__thesis">
            <h1 className="dg-hero__title">
              Drop-in Go replacement for flutter test, flutter analyze, and dart
              format.
            </h1>

            <p className="prose-measure dg-hero__lead">
              Identical CLI arguments, identical output and exit codes, and
              automatic zero-risk hand-off to stock Flutter and Dart tools
              whenever an option or SDK is not ported yet.
            </p>

            <div className="dg-hero__actions">
              <a
                href="#benchmarks"
                className="btn btn--primary pressable dg-hero__cta"
              >
                Explore benchmarks
              </a>
              <a
                href="#releases"
                className="btn btn--secondary pressable dg-hero__cta"
              >
                Releases &amp; changelog
              </a>
            </div>

            <ul className="dg-hero__facts" aria-label="Verified compatibility">
              <li className="dg-hero__fact">
                <CheckCircleIcon
                  size={15}
                  strokeWidth={1.75}
                  className="dg-hero__fact-icon"
                />
                <span>
                  <span className="dg-hero__fact-mono">
                    {latestDataset.measuredPairCount}/
                    {latestDataset.measuredPairCount}
                  </span>{' '}
                  measured pairs, same exit code
                </span>
              </li>
              <li className="dg-hero__fact">
                <CpuIcon
                  size={15}
                  strokeWidth={1.75}
                  className="dg-hero__fact-icon dg-hero__fact-icon--neutral"
                />
                <span className="dg-hero__fact-mono">
                  Flutter {data.supportedSdk.flutter} · Dart{' '}
                  {data.supportedSdk.dart}
                </span>
              </li>
              <li className="dg-hero__fact">
                <TerminalIcon
                  size={15}
                  strokeWidth={1.75}
                  className="dg-hero__fact-icon dg-hero__fact-icon--neutral"
                />
                <span>macOS &amp; Linux · arm64 &amp; x86-64</span>
              </li>
            </ul>
          </div>

          <ChronometerReplay dataset={latestDataset} />
        </div>

        <InstallPanel
          latestTag={data.latestTag}
          supportedSdk={data.supportedSdk}
        />
      </div>
    </section>
  );
}
