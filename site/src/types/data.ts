export type CommandName = 'format' | 'analyze' | 'test';

export type ExecutionPath = 'native' | 'hand-off' | 'not run';

export interface SamplePoint {
  run: string;
  seconds: number;
  /** null when memory was not measured */
  peakMb: number | null;
  exit: number;
}

export interface MetricStats {
  median: number;
  min: number;
  max: number;
  count: number;
  /** null when memory was not measured */
  peakMb: number | null;
  exitCodes: number[];
  samples: SamplePoint[];
}

export interface BenchmarkProjectMeta {
  name: string;
  repo: string;
  repoUrl: string;
  sha: string;
  packagePath: string;
  dartFilesLib?: number;
  dartFilesTest?: number;
  suiteNote?: string;
}

export interface FormatBenchmarkRow {
  project: string;
  path: Exclude<ExecutionPath, 'not run'>;
  stock: MetricStats;
  dartgo: MetricStats;
  /** stock.median / dartgo.median; > 1 means dartgo is faster */
  speedup: number;
  /** v0.5.0+: repeat runs that hit dartgo's format cache */
  dartgoCached?: MetricStats;
  /** stock.median / dartgoCached.median */
  cachedSpeedup?: number;
  /** dartgoCached was timed in milliseconds, so cachedSpeedup is not just a lower bound */
  cachedInMs?: boolean;
}

export interface AnalyzeBenchmarkRow {
  project: string;
  path: Exclude<ExecutionPath, 'not run'>;
  /** Primary cold stock metric (for gallery v0.2.0-rc1, the 5-run cold median 15.71s) */
  coldStock: MetricStats;
  /** Present when coldStock aggregates supplemental cold runs (e.g. gallery single initial 14.75s) */
  coldStockSingle?: MetricStats;
  coldNote?: string;
  warmStock: MetricStats;
  dartgo: MetricStats;
  /** coldStock.median / dartgo.median */
  vsColdSpeedup: number;
  /** coldStockSingle.median / dartgo.median when coldStockSingle is set */
  vsColdSingleSpeedup?: number;
  /** warmStock.median / dartgo.median */
  vsWarmSpeedup: number;
  /** v0.5.0+: repeat runs that hit dartgo's analyze cache */
  dartgoCached?: MetricStats;
  /** warmStock.median / dartgoCached.median: both tools with their caches warm */
  vsWarmCachedSpeedup?: number;
  /** dartgoCached was timed in milliseconds, so vsWarmCachedSpeedup is not just a lower bound */
  cachedInMs?: boolean;
  /** v0.6.0+: runs after a comment edit in the largest file of lib/, both tools warm */
  edited?: TestPhaseComparison & { file: string; lines: number };
}

export interface TestPhaseComparison {
  stock: MetricStats;
  dartgo: MetricStats;
  /** stock.median / dartgo.median */
  speedup: number;
}

export interface TestBenchmarkRow {
  project: string;
  path: ExecutionPath;
  note?: string;
  /** First run in a fresh checkout (includes compilation) */
  run1: TestPhaseComparison | null;
  /** Subsequent runs 2-3 (warm compiled test programs) */
  warmRuns: TestPhaseComparison | null;
  /** All test runs 1-3 combined (used by v0.1.0 summary) */
  allRuns: TestPhaseComparison | null;
}

export interface ParityRow {
  project: string;
  formatExits: string;
  analyzeExits: string;
  diagnosticLines: string;
  testExits: string;
  normalizedTestRecords: string;
  note?: string;
}

export interface HandoffLog {
  project: string;
  command: CommandName;
  occurrences: number;
  files: string[];
  stderrLine: string;
}

export interface GalleryPhaseRun {
  label: string;
  command: string;
  loadWall: string;
  linkWall: string;
  analysisWall: string;
  reportedWall: string;
  gnuTimeWallSeconds: number;
  gnuTimePeakKiB: number;
  issuesFound: number;
}

export interface CpuProfileNode {
  flat: string;
  flatPercent: string;
  sumPercent: string;
  cum: string;
  cumPercent: string;
  symbol: string;
}

export interface GalleryDiagnostics {
  repeatedColdSamples: number[];
  repeatedColdMedian: number;
  repeatedColdMin: number;
  repeatedColdMax: number;
  vsRepeatedColdSpeedup: number;
  conclusion: string;
  phaseRuns: GalleryPhaseRun[];
  cpuProfileMeta: {
    duration: string;
    totalSamples: string;
    droppedNote: string;
    interpretation: string;
  };
  cpuProfileTop: CpuProfileNode[];
}

export interface BenchmarkMachineMeta {
  os: string;
  kernel: string;
  cpu: string;
  vcpus: number;
  ramKiB: number;
  ramGiB: number;
  swap: string;
  goVersion: string;
  flutterSha?: string;
  engineSha?: string;
  dartgoVersionOutput?: string;
  binarySha256?: string;
}

export interface BenchmarkDataset {
  id: 'v060' | 'v050' | 'v040' | 'v030' | 'v020rc1' | 'v010';
  tag: string;
  label: string;
  sdkTarget: {
    flutter: string;
    dart: string;
    dartStyle?: string;
  };
  sourceFile: string;
  /** v0.6.0+: runs of tool/bench-edit.py */
  editSourceFile?: string;
  recordCount: number;
  measuredPairCount: number;
  summaryBullets: string[];
  machine: BenchmarkMachineMeta;
  methodology: {
    summary: string;
    formatProtocol: string;
    analyzeProtocol: string;
    testProtocol: string;
    reproduceSnippet: string;
    caveats: string[];
  };
  projects: BenchmarkProjectMeta[];
  format: FormatBenchmarkRow[];
  analyze: AnalyzeBenchmarkRow[];
  test: TestBenchmarkRow[];
  parity: ParityRow[];
  handoffs: HandoffLog[];
  galleryDiagnostics?: GalleryDiagnostics;
  corrections?: string[];
}

export interface CommandFlag {
  flag: string;
  notes: string;
  category?: string;
}

export interface VerificationCheck {
  label: string;
  command?: string;
  detail: string;
}

export interface CommandSpec {
  id: CommandName;
  command: string;
  replaces: string;
  tagline: string;
  docPath: string;
  whyFaster: string;
  sdkRequirement: string;
  examples: string[];
  flags: CommandFlag[];
  handoffExample: string;
  handoffTriggers: string[];
  knownDifferences: string[];
  verificationChecks: VerificationCheck[];
  /** Command-specific extra metadata (e.g. test-normalize, GOMEMLIMIT, dart_style pin) */
  highlights: Array<{ label: string; value: string }>;
}

export interface ReleaseAsset {
  name: string;
  sizeBytes: number;
  downloadUrl: string;
  platform?: string;
}

export interface ReleaseEntry {
  tag: string;
  name: string;
  publishedAt: string;
  htmlUrl: string;
  isLatest: boolean;
  sdkTarget: {
    flutter: string;
    dart: string;
    dartStyle?: string;
  };
  headline: string;
  highlights: string[];
  actionsSnippet: string;
  installSnippet: string;
  body: string;
  assets: ReleaseAsset[];
}

export interface UnreleasedCommit {
  sha: string;
  headline: string;
  date: string;
}

export interface UnreleasedUpdate {
  prNumber: number;
  title: string;
  url: string;
  mergedAt: string;
  scope: string;
  highlights: string[];
  benchmarkHighlights?: Array<{
    project: string;
    detail: string;
  }>;
  commits: UnreleasedCommit[];
}

export interface SupportedSdkInfo {
  flutter: string;
  flutterRange?: string;
  dart: string;
  dartRange?: string;
  dartStyle: string;
  goMin: string;
  platforms: string[];
  previousReleaseFor347: string;
  unsupportedNote: string;
}

export interface GeneratedSiteData {
  generatedAt: string;
  repoUrl: string;
  latestTag: string;
  supportedSdk: SupportedSdkInfo;
  benchmarks: {
    v060: BenchmarkDataset;
    v050: BenchmarkDataset;
    v040: BenchmarkDataset;
    v030: BenchmarkDataset;
    v020rc1: BenchmarkDataset;
    v010: BenchmarkDataset;
  };
  commands: CommandSpec[];
  releases: ReleaseEntry[];
  updates: UnreleasedUpdate[];
}
