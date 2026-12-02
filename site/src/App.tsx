import rawSiteData from './data/generated.json';
import type { GeneratedSiteData } from './types/data';
import { Header } from './components/Header';
import { HeroSection } from './components/HeroSection';
import { BenchmarksSection } from './components/BenchmarksSection';
import { CommandsSection } from './components/CommandsSection';
import { ReleasesSection } from './components/ReleasesSection';
import { Footer } from './components/Footer';

const siteData = rawSiteData as GeneratedSiteData;

export function App() {
  const sdkLabel = `Flutter ${siteData.supportedSdk.flutter} · Dart ${siteData.supportedSdk.dart}`;

  return (
    <div id="top">
      <a href="#main" className="skip-link">
        Skip to content
      </a>

      <Header
        repoUrl={siteData.repoUrl}
        sdkLabel={sdkLabel}
        latestTag={siteData.latestTag}
      />

      <main id="main">
        <HeroSection data={siteData} />
        <BenchmarksSection
          benchmarks={siteData.benchmarks}
          repoUrl={siteData.repoUrl}
        />
        <CommandsSection
          commands={siteData.commands}
          supportedSdk={siteData.supportedSdk}
          latestTag={siteData.latestTag}
          repoUrl={siteData.repoUrl}
        />
        <ReleasesSection
          releases={siteData.releases}
          updates={siteData.updates}
          latestTag={siteData.latestTag}
          repoUrl={siteData.repoUrl}
        />
      </main>

      <Footer
        repoUrl={siteData.repoUrl}
        sdkLabel={sdkLabel}
        latestTag={siteData.latestTag}
      />
    </div>
  );
}

export default App;
