import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const SITE_DIR = path.resolve(__dirname, '..');
const REPO_DIR = path.resolve(SITE_DIR, '..');
const DATA_DIR = path.join(SITE_DIR, 'src', 'data');

const REPO_URL = 'https://github.com/codenameakshay/dartgo';

function round2(n) {
  return Math.round((n + Number.EPSILON) * 100) / 100;
}

function round3(n) {
  return Math.round((n + Number.EPSILON) * 1000) / 1000;
}

function round1(n) {
  return Math.round((n + Number.EPSILON) * 10) / 10;
}

function computeMedian(values) {
  if (values.length === 0) return 0;
  const sorted = [...values].sort((a, b) => a - b);
  const mid = Math.floor(sorted.length / 2);
  if (sorted.length % 2 === 1) {
    return sorted[mid];
  }
  return (sorted[mid - 1] + sorted[mid]) / 2;
}

function buildMetricStats(records) {
  if (!records || records.length === 0) {
    throw new Error('Cannot build MetricStats from empty records');
  }
  const seconds = records.map((r) => r.seconds);
  const peaks = records.map((r) => r.peak_mb);
  const exitCodes = [...new Set(records.map((r) => r.exit))];
  return {
    median: round3(computeMedian(seconds)),
    min: round2(Math.min(...seconds)),
    max: round2(Math.max(...seconds)),
    count: records.length,
    peakMb: round1(Math.max(...peaks)),
    exitCodes,
    samples: records.map((r) => ({
      run: String(r.run),
      seconds: r.seconds,
      peakMb: r.peak_mb,
      exit: r.exit,
    })),
  };
}

function readJsonl(relPath) {
  const fullPath = path.join(REPO_DIR, relPath);
  const raw = fs.readFileSync(fullPath, 'utf8').trim();
  if (!raw) return [];
  return raw.split('\n').map((line, index) => {
    const rec = JSON.parse(line);
    if (
      typeof rec.project !== 'string' ||
      typeof rec.tool !== 'string' ||
      typeof rec.command !== 'string' ||
      typeof rec.seconds !== 'number' ||
      typeof rec.peak_mb !== 'number' ||
      typeof rec.exit !== 'number'
    ) {
      throw new Error(`Invalid JSONL record at ${relPath}:${index + 1}`);
    }
    return rec;
  });
}

// Records of tool/bench-edit.py: milliseconds, no memory.
function readEditJsonl(relPath) {
  const raw = fs.readFileSync(path.join(REPO_DIR, relPath), 'utf8').trim();
  return raw.split('\n').map((line, index) => {
    const rec = JSON.parse(line);
    if (
      typeof rec.project !== 'string' ||
      typeof rec.tool !== 'string' ||
      typeof rec.what !== 'string' ||
      typeof rec.ms !== 'number' ||
      typeof rec.exit !== 'number'
    ) {
      throw new Error(`Invalid JSONL record at ${relPath}:${index + 1}`);
    }
    return rec;
  });
}

const medianMs = (records) => computeMedian(records.map((r) => r.ms));

// Like buildMetricStats, to a tenth of a millisecond. peakMb comes from the GNU time runs, if any.
function buildMsStats(records, peakMb = null, runPrefix = '') {
  if (records.length === 0) {
    throw new Error('Cannot build MetricStats from empty records');
  }
  const seconds = (ms) => Math.round(ms * 10) / 10000;
  const ms = records.map((r) => r.ms);
  return {
    median: seconds(computeMedian(ms)),
    min: seconds(Math.min(...ms)),
    max: seconds(Math.max(...ms)),
    count: records.length,
    peakMb,
    exitCodes: [...new Set(records.map((r) => r.exit))],
    samples: records.map((r) => ({ run: `${runPrefix}${r.run + 1}`, seconds: seconds(r.ms), peakMb: null, exit: r.exit })),
  };
}

function sortNumericRuns(records) {
  return [...records].sort((a, b) => Number(a.run) - Number(b.run));
}

function buildFormatRows(records, projectOrder, handoffProjects) {
  return projectOrder.map((project) => {
    const stockRecords = sortNumericRuns(
      records.filter((r) => r.project === project && r.command === 'format' && r.tool === 'dart'),
    );
    const dartgoRecords = sortNumericRuns(
      records.filter((r) => r.project === project && r.command === 'format' && r.tool === 'dartgo'),
    );
    const stock = buildMetricStats(stockRecords);
    const dartgo = buildMetricStats(dartgoRecords);
    return {
      project,
      path: handoffProjects.has(project) ? 'hand-off' : 'native',
      stock,
      dartgo,
      speedup: round2(stock.median / dartgo.median),
    };
  });
}

function buildAnalyzeRows(records, projectOrder, handoffProjects, galleryColdNote) {
  return projectOrder.map((project) => {
    const flutterRecords = records.filter(
      (r) => r.project === project && r.command === 'analyze' && r.tool === 'flutter',
    );
    const dartgoRecords = sortNumericRuns(
      records.filter((r) => r.project === project && r.command === 'analyze' && r.tool === 'dartgo'),
    );

    const singleCold = flutterRecords.filter((r) => r.run === 'cold');
    const extraCold = flutterRecords
      .filter((r) => String(r.run).startsWith('cold-extra-'))
      .sort((a, b) => String(a.run).localeCompare(String(b.run)));
    const warmRecords = sortNumericRuns(
      flutterRecords.filter((r) => !String(r.run).startsWith('cold')),
    );

    const warmStock = buildMetricStats(warmRecords);
    const dartgo = buildMetricStats(dartgoRecords);

    if (project === 'gallery' && extraCold.length > 0) {
      const allCold = [...singleCold, ...extraCold];
      const coldStock = buildMetricStats(allCold);
      const coldStockSingle = buildMetricStats(singleCold);
      return {
        project,
        path: handoffProjects.has(project) ? 'hand-off' : 'native',
        coldStock,
        coldStockSingle,
        coldNote: galleryColdNote,
        warmStock,
        dartgo,
        vsColdSpeedup: round2(coldStock.median / dartgo.median),
        vsColdSingleSpeedup: round2(coldStockSingle.median / dartgo.median),
        vsWarmSpeedup: round2(warmStock.median / dartgo.median),
      };
    }

    const coldStock = buildMetricStats(singleCold);
    return {
      project,
      path: handoffProjects.has(project) ? 'hand-off' : 'native',
      coldStock,
      warmStock,
      dartgo,
      vsColdSpeedup: round2(coldStock.median / dartgo.median),
      vsWarmSpeedup: round2(warmStock.median / dartgo.median),
    };
  });
}

function buildTestRows(records, projectOrder, handoffProjects, notRunNotes) {
  return projectOrder.map((project) => {
    const flutterRecords = sortNumericRuns(
      records.filter((r) => r.project === project && r.command === 'test' && r.tool === 'flutter'),
    );
    const dartgoRecords = sortNumericRuns(
      records.filter((r) => r.project === project && r.command === 'test' && r.tool === 'dartgo'),
    );

    if (flutterRecords.length === 0 || dartgoRecords.length === 0) {
      return {
        project,
        path: 'not run',
        note: notRunNotes[project] || 'No test suite measured.',
        run1: null,
        warmRuns: null,
        allRuns: null,
      };
    }

    const fRun1 = flutterRecords.filter((r) => String(r.run) === '1');
    const dRun1 = dartgoRecords.filter((r) => String(r.run) === '1');
    const fWarm = flutterRecords.filter((r) => String(r.run) !== '1');
    const dWarm = dartgoRecords.filter((r) => String(r.run) !== '1');

    const stockRun1 = buildMetricStats(fRun1);
    const dartgoRun1 = buildMetricStats(dRun1);
    const stockWarm = buildMetricStats(fWarm);
    const dartgoWarm = buildMetricStats(dWarm);
    const stockAll = buildMetricStats(flutterRecords);
    const dartgoAll = buildMetricStats(dartgoRecords);

    return {
      project,
      path: handoffProjects.has(project) ? 'hand-off' : 'native',
      note: notRunNotes[project],
      run1: {
        stock: stockRun1,
        dartgo: dartgoRun1,
        speedup: round2(stockRun1.median / dartgoRun1.median),
      },
      warmRuns: {
        stock: stockWarm,
        dartgo: dartgoWarm,
        speedup: round2(stockWarm.median / dartgoWarm.median),
      },
      allRuns: {
        stock: stockAll,
        dartgo: dartgoAll,
        speedup: round2(stockAll.median / dartgoAll.median),
      },
    };
  });
}

function buildV030Dataset() {
  const sourceFile = 'docs/benchmarks/v0.3.0-linux.jsonl';
  const records = readJsonl(sourceFile);

  const projectOrder = [
    'provider',
    'flutter_hooks',
    'flutter_bloc',
    'go_router',
    'wonderous',
    'gallery',
    'lottie',
    'flutter_svg',
    'samples',
  ];

  const projects = [
    {
      name: 'provider',
      repo: 'rrousselGit/provider',
      repoUrl: 'https://github.com/rrousselGit/provider',
      sha: '3ed4c6d6b1700c08256f25a034bb93f943bd7236',
      packagePath: 'packages/provider',
      suiteNote: 'Inherited analyzer failure (7 diagnostics, exit 1 on both tools).',
    },
    {
      name: 'flutter_hooks',
      repo: 'rrousselGit/flutter_hooks',
      repoUrl: 'https://github.com/rrousselGit/flutter_hooks',
      sha: '1c47821832bdc45a04b61248d99725e9f45690b7',
      packagePath: 'packages/flutter_hooks',
    },
    {
      name: 'flutter_bloc',
      repo: 'felangel/bloc',
      repoUrl: 'https://github.com/felangel/bloc',
      sha: '3a123e219e9e6cc21483acece82d49504119cd70',
      packagePath: 'packages/flutter_bloc',
      suiteNote: 'Inherited analyzer failure (10 diagnostics, exit 1 on both tools).',
    },
    {
      name: 'go_router',
      repo: 'flutter/packages',
      repoUrl: 'https://github.com/flutter/packages/tree/main/packages/go_router',
      sha: '8783af41acdbd89dd3acb44f76988c6e45363de6',
      packagePath: 'packages/go_router',
      suiteNote: 'Analyzed natively in v0.3.0 (v0.2.0 handed off due to fix_data.yaml).',
    },
    {
      name: 'wonderous',
      repo: 'gskinnerTeam/flutter-wonderous-app',
      repoUrl: 'https://github.com/gskinnerTeam/flutter-wonderous-app',
      sha: '30ccc36a276223ebbb85dbb290d6ff2facf001ed',
      packagePath: '.',
      suiteNote: 'No test/*_test.dart directory; format exits 1 (changes needed) and analyze exits 1 (35 diagnostics) on both tools.',
    },
    {
      name: 'gallery',
      repo: 'flutter/gallery',
      repoUrl: 'https://github.com/flutter/gallery',
      sha: 'd12640d4b08ee6e706fd8c64a83fba0620c9aa8d',
      packagePath: '.',
      suiteNote: '687 analyzer diagnostics (exit 1); 5 of 7 test files fail to compile on Flutter 3.50.1 (2 successes, 5 errors; 5,892 compiler stderr lines matched identically on both tools).',
    },
    {
      name: 'lottie',
      repo: 'xvrh/lottie-flutter',
      repoUrl: 'https://github.com/xvrh/lottie-flutter',
      sha: 'ccd33cf015f07f546a8ba96cba969a459ecd2bbd',
      packagePath: '.',
      suiteNote: '1,583 test successes and 34 golden-image errors per run (exit 1) on both tools; files load fonts so each runs in a solo tester.',
    },
    {
      name: 'flutter_svg',
      repo: 'flutter/packages',
      repoUrl: 'https://github.com/flutter/packages/tree/main/third_party/packages/flutter_svg',
      sha: '6944234080980b32f2c12afb98b693d3a55a01e7',
      packagePath: 'third_party/packages/flutter_svg',
    },
    {
      name: 'samples',
      repo: 'flutter/samples',
      repoUrl: 'https://github.com/flutter/samples/tree/main/testing_app',
      sha: 'a5bccd247163b1017d2eb9320cf3b94a95ccfb5e',
      packagePath: 'testing_app',
    },
  ];

  const format = buildFormatRows(
    records,
    projectOrder,
    new Set(['provider', 'flutter_hooks', 'flutter_bloc', 'gallery']),
  );
  const analyze = buildAnalyzeRows(
    records,
    projectOrder,
    new Set(),
    'Headline uses 5 cache-cleared cold runs (22.05, 22.61, 23.03, 23.22, 23.50s → median 23.03s, 0.86× against dartgo 26.65s).',
  );
  const test = buildTestRows(records, projectOrder, new Set(), {
    wonderous: 'Wonderous has no test/*_test.dart; the harness skips tests (not a measured hand-off).',
    gallery:
      'Gallery tests run natively in v0.3.0 (v0.2.0 handed off). 5 of 7 files fail to compile on Flutter 3.50.1; dartgo isolates failing files, emits identical 5,892 stderr lines, and caches the error partition on warm runs (20.92×).',
    lottie:
      'Every test file loads fonts via FontLoader, so each runs in its own solo flutter_tester process coordinated by a localhost WebSocket host.',
  });

  const parity = [
    { project: 'provider', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '7/7', testExits: '0/0', normalizedTestRecords: '280/280, 280/280, 280/280' },
    { project: 'flutter_hooks', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '224/224, 224/224, 224/224' },
    { project: 'flutter_bloc', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '10/10', testExits: '0/0', normalizedTestRecords: '94/94, 94/94, 94/94' },
    { project: 'go_router', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '482/482, 482/482, 482/482', note: 'Native analyze & test (0 hand-offs)' },
    { project: 'wonderous', formatExits: '1/1', analyzeExits: '1/1', diagnosticLines: '35/35', testExits: 'not run', normalizedTestRecords: 'not run' },
    { project: 'gallery', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '687/687', testExits: '1/1', normalizedTestRecords: '7/7, 7/7, 7/7', note: '2 successes, 5 compile errors; 5,892 identical stderr lines' },
    { project: 'lottie', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '1/1', normalizedTestRecords: '1617/1617, 1617/1617, 1617/1617', note: '1,583 successes, 34 golden mismatches' },
    { project: 'flutter_svg', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '95/95, 95/95, 95/95' },
    { project: 'samples', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '9/9, 9/9, 9/9' },
  ];

  const handoffs = [
    {
      project: 'provider',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 2.12, below 3.7), which is not ported',
    },
    {
      project: 'flutter_hooks',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: example/lib/custom_hook_function.dart uses the short style (language version 3.6, below 3.7), which is not ported',
    },
    {
      project: 'flutter_bloc',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 3.0, below 3.7), which is not ported',
    },
    {
      project: 'gallery',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: lib/codeviewer/code_displayer.dart uses the short style (language version 3.1, below 3.7), which is not ported',
    },
  ];

  return {
    id: 'v030',
    tag: 'v0.3.0',
    label: 'v0.3.0 (Flutter 3.50.1 · Previous)',
    sdkTarget: {
      flutter: '3.50.1',
      dart: '3.14.0',
      dartStyle: '3.1.14',
    },
    sourceFile,
    recordCount: records.length,
    measuredPairCount: 114,
    summaryBullets: [
      'Test: faster on all 8 projects with tests — 1.01× to 2.02× on the first run in a fresh checkout (0.6–1.0 GiB RSS) and 1.09× to 4.82× on repeat runs (gallery: 20.92×).',
      'Analyze: 1.68× to 2.20× faster than cold flutter analyze on 7 of 9 projects (flutter_bloc 0.91×, gallery 0.86×); go_router now runs natively with 0 hand-offs (1.3–4.1 GiB RSS).',
      'Format: 1.78× to 2.40× faster on current-style code; pre-3.7 short-style packages hand off to dart format (~0.07s overhead on small packages).',
      'Correctness: 114/114 measured pairs exited identically with matching analyzer diagnostics, normalized test results, and byte-identical test stderr.',
    ],
    machine: {
      os: 'Ubuntu 24.04.4 LTS',
      kernel: 'Linux 6.8.0-117-generic x86_64 (Boat VM, default size)',
      cpu: 'AMD EPYC',
      vcpus: 4,
      ramKiB: 8130932,
      ramGiB: 7.75,
      swap: 'default',
      goVersion: '1.27.4',
      flutterSha: 'ae9b586f34a8443573f82ef57c3bf914a908cbf7',
      engineSha: '4d35714800',
      dartgoVersionOutput: 'dartgo v0.3.0-rc2 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)',
      binarySha256: '8a439a059c854380e4c4ffcc4af64426bf80a06351b49f54c5fcc5aef48156c9',
    },
    methodology: {
      summary:
        'Sequential single-project runs via tool/bench-public.sh on a 4-vCPU Linux VM (v0.3.0-rc2, commit 04e89c8; identical code to v0.3.0) with ~/.cache/dartgo cleared before each project.',
      formatProtocol: 'One unrecorded warm-up pair, followed by 5 alternating dart format / dartgo format pairs.',
      analyzeProtocol:
        'One cold flutter analyze after deleting ~/.dartServer (5 total cold runs on gallery), 3 unmeasured stock warm-ups, then 5 alternating warm-stock / dartgo pairs.',
      testProtocol: '~/.cache/dartgo deleted before each project; 3 alternating flutter test / dartgo test pairs at -j 2 with JSON file reporter.',
      reproduceSnippet:
        'git clone --depth 1 https://github.com/rrousselGit/provider\n(cd provider/packages/provider && flutter pub get)\nrm -rf ~/.cache/dartgo\nRESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider',
      caveats: [
        'This run and the v0.2.0 run used different hosts of the same VM size: stock commands took ~1.5× longer here, so compare speed-ups rather than raw seconds across releases.',
        'Cold removes ~/.dartServer only, not OS page or pub caches; stock test runs first and can warm shared artifacts.',
        'RSS is maximum observed peak MiB across measured runs via GNU time (including child processes / hand-offs), not Go heap size.',
        'Gallery tests fail to compile on Flutter 3.50.1 in both tools; dartgo caches compile-failure partitions until source edits, explaining the 20.92× warm run.',
      ],
    },
    projects,
    format,
    analyze,
    test,
    parity,
    handoffs,
  };
}

// v0.4.0 reran the v0.3.0 harness on the same pinned projects and VM size, so it reuses
// that dataset's project list, parity ledger and hand-off lines (all unchanged).
function buildV040Dataset(v030) {
  const sourceFile = 'docs/benchmarks/v0.4.0-linux.jsonl';
  const records = readJsonl(sourceFile);
  const projectOrder = v030.projects.map((p) => p.name);

  const format = buildFormatRows(
    records,
    projectOrder,
    new Set(['provider', 'flutter_hooks', 'flutter_bloc', 'gallery']),
  );
  const analyze = buildAnalyzeRows(records, projectOrder, new Set(), '');
  const test = buildTestRows(records, projectOrder, new Set(), {
    wonderous: 'Wonderous has no test/*_test.dart; the harness skips tests (not a measured hand-off).',
    gallery:
      '5 of 7 files fail to compile on Flutter 3.50.1 in both tools; dartgo emits identical compiler stderr and caches the error partition on warm runs (22.76×).',
    lottie:
      'Every test file loads fonts via FontLoader, so each runs in its own solo flutter_tester process. Single-sample first runs: 0.92× here is within run-to-run noise (v0.4.0 has no test changes).',
  });

  return {
    id: 'v040',
    tag: 'v0.4.0',
    label: 'v0.4.0 (Flutter 3.50.1 · Previous)',
    sdkTarget: v030.sdkTarget,
    sourceFile,
    recordCount: records.length,
    measuredPairCount: 114,
    summaryBullets: [
      'Analyze: 1.72× to 3.49× faster than cold flutter analyze on all 9 projects (v0.3.0: 7 of 9), with identical diagnostics (1.5–3.8 GiB RSS).',
      'Test: first run in a fresh checkout 0.92× to 2.06× (single samples; test is unchanged from v0.3.0), repeat runs 1.16× to 4.58× (gallery: 22.76×).',
      'Format: 2.50× to 5.00× faster on current-style code; pre-3.7 short-style packages hand off to dart format.',
      'Correctness: 114/114 measured pairs exited identically with matching analyzer diagnostics, formatter output and normalized test results.',
    ],
    machine: {
      ...v030.machine,
      goVersion: '1.27.0',
      dartgoVersionOutput: 'dartgo v0.4.0 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)',
      binarySha256: '401e5142e48f7b474e7081d234928f88b03de670367b73c2d95fd230eae556a5',
    },
    methodology: {
      ...v030.methodology,
      summary:
        'Sequential single-project runs via tool/bench-public.sh on a 4-vCPU Linux VM with the published v0.4.0 linux-amd64 release binary and ~/.cache/dartgo cleared before each project.',
      analyzeProtocol:
        'One cold flutter analyze after deleting ~/.dartServer, 3 unmeasured stock warm-ups, then 5 alternating warm-stock / dartgo pairs.',
      caveats: [
        'This host was faster than the v0.3.0 run’s host (stock commands took about 0.6–0.7× as long), so compare speed-ups rather than raw seconds across releases.',
        'Cold removes ~/.dartServer only, not OS page or pub caches; stock test runs first and can warm shared artifacts.',
        'Test run 1 is a single sample per tool; lottie (0.92×) and samples (0.97×) fall within run-to-run noise.',
        'RSS is maximum observed peak MiB across measured runs via GNU time (including child processes / hand-offs), not Go heap size.',
      ],
    },
    projects: v030.projects,
    format,
    analyze,
    test,
    parity: v030.parity,
    handoffs: v030.handoffs,
  };
}

// v0.5.0 and later reran the same projects with dartgo's caches. dartgo's numeric runs are timed
// with DARTGO_NO_CACHE=1; "fill" writes the cache and "cached-N" are unchanged repeats. `facts`
// has what the raw runs do not say. With an editSourceFile, cached runs come from there in
// milliseconds, and analyze also has runs after an edit.
function buildCachedDataset(v030, facts) {
  const { sourceFile, editSourceFile } = facts;
  const all = readJsonl(sourceFile);
  const edits = editSourceFile ? readEditJsonl(editSourceFile) : [];
  const editRuns = (project, tool, what) =>
    edits.filter((r) => r.project === project && r.tool === tool && r.what === what);
  const isCacheRun = (r) => r.tool === 'dartgo' && /^(fill|cached-)/.test(String(r.run));
  const records = all.filter((r) => !isCacheRun(r));
  const cachedRuns = (project, command) =>
    all.filter((r) => r.project === project && r.command === command && String(r.run).startsWith('cached-'));
  const projectOrder = v030.projects.map((p) => p.name);
  const format = buildFormatRows(records, projectOrder, new Set(facts.formatHandoffs)).map((row) => {
    const dartgoCached = buildMetricStats(cachedRuns(row.project, 'format'));
    if (editSourceFile) {
      const runs = editRuns(row.project, facts.tag, 'format unchanged');
      const exact = buildMsStats(runs, dartgoCached.peakMb, 'cached-');
      return { ...row, dartgoCached: exact, cachedSpeedup: round2((row.stock.median * 1000) / medianMs(runs)), cachedInMs: true };
    }
    return { ...row, dartgoCached, cachedSpeedup: round2(row.stock.median / Math.max(0.01, dartgoCached.median)) };
  });
  const analyze = buildAnalyzeRows(records, projectOrder, new Set(), '').map((row) => {
    const dartgoCached = buildMetricStats(cachedRuns(row.project, 'analyze'));
    if (editSourceFile) {
      const runs = editRuns(row.project, facts.tag, 'analyze unchanged');
      const exact = buildMsStats(runs, dartgoCached.peakMb, 'cached-');
      const what = 'analyze after edit, largest file';
      const dartgoEdit = editRuns(row.project, facts.tag, what);
      const stockEdit = editRuns(row.project, 'flutter', what);
      return {
        ...row,
        dartgoCached: exact,
        vsWarmCachedSpeedup: round2((row.warmStock.median * 1000) / medianMs(runs)),
        cachedInMs: true,
        edited: {
          stock: buildMsStats(stockEdit),
          dartgo: buildMsStats(dartgoEdit),
          speedup: round2(medianMs(stockEdit) / medianMs(dartgoEdit)),
          file: dartgoEdit[0].file,
          lines: dartgoEdit[0].lines,
        },
      };
    }
    return { ...row, dartgoCached, vsWarmCachedSpeedup: round2(row.warmStock.median / Math.max(0.01, dartgoCached.median)) };
  });
  const test = buildTestRows(records, projectOrder, new Set(), facts.testNotes);
  const projects = v030.projects.map((p) =>
    facts.projectNotes[p.name] ? { ...p, suiteNote: facts.projectNotes[p.name] } : p,
  );
  const handoffs = facts.formatHandoffs.length === 0 ? [] : v030.handoffs.map((h) => ({
    ...h,
    occurrences: facts.formatHandoffFiles.length,
    files: [...facts.formatHandoffFiles],
  }));
  return {
    id: facts.id,
    tag: facts.tag,
    label: facts.label,
    sdkTarget: v030.sdkTarget,
    sourceFile,
    editSourceFile,
    recordCount: all.length + edits.length,
    measuredPairCount: facts.measuredPairCount,
    summaryBullets: facts.summaryBullets,
    machine: facts.machine,
    methodology: {
      ...v030.methodology,
      summary: facts.methodologySummary,
      formatProtocol:
        'One unrecorded warm-up pair, 5 alternating dart format / dartgo format pairs with dartgo’s cache off (DARTGO_NO_CACHE=1), then 1 dartgo cache-fill run and 5 cached repeats.' +
        (facts.formatRepeatProtocol ?? ''),
      analyzeProtocol:
        'One cold flutter analyze after deleting ~/.dartServer, 3 unmeasured stock warm-ups, 5 alternating warm-stock / dartgo pairs with dartgo’s cache off, then 1 dartgo cache-fill run and 5 cached repeats.' +
        (facts.editProtocol ?? ''),
      reproduceSnippet:
        'git clone --depth 1 https://github.com/rrousselGit/provider\n(cd provider/packages/provider && flutter pub get)\nrm -rf ~/.cache/dartgo\nRESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider' +
        (editSourceFile
          ? `\nRESULTS=edit.jsonl tool/bench-edit.py provider provider/packages/provider ${facts.tag}="$(command -v dartgo)"`
          : ''),
      caveats: facts.caveats,
    },
    projects,
    format,
    analyze,
    test,
    parity: facts.parity,
    handoffs,
  };
}

// Run-specific facts for v0.5.0, filled in from the sweep report.
const V050 = {
  id: 'v050',
  tag: 'v0.5.0',
  label: 'v0.5.0 (Flutter 3.50.1 · Previous)',
  sourceFile: 'docs/benchmarks/v0.5.0-linux.jsonl',
  formatHandoffs: ['provider', 'flutter_hooks', 'flutter_bloc', 'gallery'],
  formatHandoffFiles: [
    'format-dartgo-0.stderr',
    'format-dartgo-1.stderr',
    'format-dartgo-2.stderr',
    'format-dartgo-3.stderr',
    'format-dartgo-4.stderr',
    'format-dartgo-5.stderr',
    'format-dartgo-fill.stderr',
    'format-dartgo-cached-1.stderr',
    'format-dartgo-cached-2.stderr',
    'format-dartgo-cached-3.stderr',
    'format-dartgo-cached-4.stderr',
    'format-dartgo-cached-5.stderr',
  ],
  projectNotes: {
    go_router: 'Analyzed natively (v0.2.0 handed off due to fix_data.yaml).',
    gallery: '687 analyzer diagnostics (exit 1); 5 of 7 test files fail to compile on Flutter 3.50.1 in both tools.',
  },
  // 114 paired runs plus 108 dartgo fill/cached runs, each compared with its stock run.
  measuredPairCount: 222,
  summaryBullets: [
    'Analyze: with its cache off, 2.60× to 4.29× faster than cold flutter analyze on all 9 projects; with its cache, an unchanged project answers in ≤10 ms with ~20 MiB, identical diagnostics.',
    'Test: first run in a fresh checkout 1.07× to 1.98× on 6 of 8 projects (samples 0.99×, gallery 0.86×); repeat runs 1.06× to 4.10×.',
    'Format: 3.4× to 4.7× faster with its cache off on current-style code (samples: 0.10 s vs 0.01 s); ≤10 ms on an unchanged project with its cache. Pre-3.7 short-style packages hand off to dart format.',
    'Correctness: 222/222 measured pairs exited identically, with identical analyzer diagnostics (cached or not) and formatter output; normalized test results matched on 7 of 8 projects (gallery: one timing-dependent stock error record).',
  ],
  machine: {
    os: 'Ubuntu 24.04.5 LTS',
    kernel: 'Linux 7.0.0-1017-oracle aarch64 (Oracle Cloud VM, shared host)',
    cpu: 'Neoverse-N1 (arm64)',
    vcpus: 4,
    ramKiB: 24548032,
    ramGiB: 23.41,
    swap: 'default',
    goVersion: '1.27.5',
    flutterSha: 'ae9b586f34a8443573f82ef57c3bf914a908cbf7',
    engineSha: '4d35714800',
    dartgoVersionOutput: 'dartgo v0.5.0 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)',
    binarySha256: '230f464a21516dc852bae935d896c71a3f5383b184af1bb04b05d18d996f932c',
  },
  methodologySummary:
    'Sequential single-project runs via tool/bench-public.sh on a 4-core Linux arm64 host with dartgo v0.5.0 built from commit 1d78b06bc and ~/.cache/dartgo cleared before each project. dartgo’s paired runs use DARTGO_NO_CACHE=1; fill and cached runs time its caches.',
  caveats: [
    'This run used an arm64 host, unlike the x86-64 VM of v0.4.0 and earlier; most stock commands took 1.5–2.5× as long here, so compare speed-ups rather than raw seconds across releases.',
    'GNU time reports whole hundredths of a second: cached times of 0.00–0.01 s mean ≤10 ms, and cached speed-ups are lower bounds computed with 0.01 s.',
    'The host is shared; each project started once the one-minute load was ≤1.5 (0.47–1.50).',
    'Cold removes ~/.dartServer only, not OS page or pub caches; stock test runs first and can warm shared artifacts.',
    'RSS is maximum observed peak MiB across measured runs via GNU time (including child processes / hand-offs), not Go heap size.',
  ],
  testNotes: {
    wonderous: 'Wonderous has no test/*_test.dart; the harness skips tests (not a measured hand-off).',
    gallery:
      '5 of 7 files fail to compile on Flutter 3.50.1 in both tools. Stock also attached a timing-dependent “compiler exited” error to l10n_test.dart’s loading test (8 vs 7 normalized records; dartgo v0.4.2 matches v0.5.0). Repeat runs gained little on this host (1.06×).',
    lottie:
      'Every test file loads fonts via FontLoader, so each runs in its own solo flutter_tester process, so it gains the least.',
  },
  parity: [
    { project: 'provider', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '7/7', testExits: '0/0', normalizedTestRecords: '280/280, 280/280, 280/280' },
    { project: 'flutter_hooks', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '224/224, 224/224, 224/224' },
    { project: 'flutter_bloc', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '10/10', testExits: '0/0', normalizedTestRecords: '94/94, 94/94, 94/94' },
    { project: 'go_router', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '482/482, 482/482, 482/482' },
    { project: 'wonderous', formatExits: '1/1', analyzeExits: '1/1', diagnosticLines: '35/35', testExits: 'not run', normalizedTestRecords: 'not run' },
    { project: 'gallery', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '687/687', testExits: '1/1', normalizedTestRecords: '8/7, 8/7, 8/7', note: 'Stock adds a timing-dependent compiler-exit error on l10n_test.dart loading; tests and exit codes match' },
    { project: 'lottie', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '1/1', normalizedTestRecords: '1617/1617, 1617/1617, 1617/1617', note: '1,583 successes, 34 golden mismatches' },
    { project: 'flutter_svg', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '95/95, 95/95, 95/95' },
    { project: 'samples', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '9/9, 9/9, 9/9' },
  ],
};

// Run-specific facts for v0.6.0, on the host of the v0.5.0 run. See docs/benchmarks.md.
const V060 = {
  ...V050,
  id: 'v060',
  tag: 'v0.6.0',
  label: 'v0.6.0 (Flutter 3.50.1 · Current)',
  sourceFile: 'docs/benchmarks/v0.6.0-linux.jsonl',
  editSourceFile: 'docs/benchmarks/v0.6.0-edit-linux.jsonl',
  formatHandoffs: [],
  formatHandoffFiles: [],
  summaryBullets: [
    'Analyze: after a comment edit in the largest file, 33 to 148 ms on 8 projects against 1.8 to 2.7 s for flutter analyze (gallery’s 50,527-line generated file: 5.2 s against 5.9 s). With no cache, 2.80× to 5.28× faster than a cold flutter analyze on all 9.',
    'Test: first run in a fresh checkout 1.06× to 1.94× on 7 of 8 projects (gallery is slower, 0.80×); repeat runs 1.09× to 4.27×.',
    'Format: about 3.3× faster or more on all 9 projects with its cache off, now including code in the pre-3.7 style; 4 to 5 ms on an unchanged project.',
    'Correctness: 222/222 measured pairs exited identically, with identical analyzer diagnostics (cached or not) and formatter output; normalized test results matched on 7 of 8 projects (gallery: one timing-dependent stock error record).',
  ],
  machine: {
    ...V050.machine,
    goVersion: '1.27.0',
    dartgoVersionOutput: 'dartgo v0.6.0 (fast path for Dart SDK 3.14.0 to 3.14.4, dart_style 3.1.14)',
    binarySha256: '2aa5c3220c29bbe4eb131acedaa047bf5725fa6d5417427c924312fa78adbd6c',
  },
  methodologySummary:
    'Sequential single-project runs via tool/bench-public.sh on a 4-core Linux arm64 host with the published v0.6.0 linux-arm64 release binary and dartgo’s cache cleared before each project. dartgo’s paired runs use DARTGO_NO_CACHE=1; fill and cached runs time its caches. tool/bench-edit.py then times edits and unchanged repeats in milliseconds.',
  formatRepeatProtocol: ' In a second session: 20 unchanged dartgo repeats, timed in milliseconds and shown as dartgo Cached.',
  editProtocol:
    ' In a second session: 10 dartgo runs with its worker on and 5 flutter analyze runs, each after a new comment line at the end of the largest file in lib/, and 20 unchanged dartgo repeats without the worker, shown as Both Cached. All analyze runs use --no-pub.',
  caveats: [
    'Same host as the v0.5.0 run, 12 days later. Single samples differ most: stock’s first test run on flutter_bloc took 20.7 s here and 11.4 s then.',
    'After an Edit times a comment, which the files that import the edited one cannot notice. An edit that changes a declaration analyzes those again and takes longer; that was not measured.',
    'The edit times need dartgo’s background worker, which exits after 10 minutes without a run. The first edit after that takes seconds, because it loads the SDK and Flutter again. The idle worker held 1.2 to 1.6 GB on three of these projects, measured on a 16-core x86-64 machine.',
    'Outside the runs in milliseconds, GNU time reports whole hundredths of a second, so the speed-ups of format runs of 0.01 to 0.03 s are not exact.',
    'Times for unchanged projects are for output that goes to a file. On a terminal, dartgo analyze takes 6 to 11 ms, and 73 ms on gallery, which prints 687 diagnostics.',
    'The host is shared; each project of the main session started once the one-minute load was ≤1.5 (0.93–1.29).',
    'Cold removes ~/.dartServer only, not OS page or pub caches; stock test runs first and can warm shared artifacts.',
    'RSS is maximum observed peak MiB across measured runs via GNU time (including child processes), not Go heap size. It was not measured for edits.',
  ],
  testNotes: {
    ...V050.testNotes,
    gallery:
      '5 of 7 files fail to compile on Flutter 3.50.1 in both tools. Stock also attached a timing-dependent “compiler exited” error to l10n_test.dart’s loading test (8 vs 7 normalized records). Repeat runs gained little (1.09×).',
  },
};

function buildV020Dataset() {
  const sourceFile = 'docs/benchmarks/v0.2.0-rc1-linux.jsonl';
  const records = readJsonl(sourceFile);

  const projectOrder = [
    'provider',
    'flutter_hooks',
    'flutter_bloc',
    'go_router',
    'wonderous',
    'gallery',
    'lottie',
    'flutter_svg',
    'samples',
  ];

  const projects = [
    {
      name: 'provider',
      repo: 'rrousselGit/provider',
      repoUrl: 'https://github.com/rrousselGit/provider',
      sha: '3ed4c6d6b1700c08256f25a034bb93f943bd7236',
      packagePath: 'packages/provider',
      suiteNote: 'Inherited analyzer failure (7 diagnostics, exit 1 on both tools).',
    },
    {
      name: 'flutter_hooks',
      repo: 'rrousselGit/flutter_hooks',
      repoUrl: 'https://github.com/rrousselGit/flutter_hooks',
      sha: '1c47821832bdc45a04b61248d99725e9f45690b7',
      packagePath: 'packages/flutter_hooks',
    },
    {
      name: 'flutter_bloc',
      repo: 'felangel/bloc',
      repoUrl: 'https://github.com/felangel/bloc',
      sha: '3a123e219e9e6cc21483acece82d49504119cd70',
      packagePath: 'packages/flutter_bloc',
      suiteNote: 'Inherited analyzer failure (10 diagnostics, exit 1 on both tools).',
    },
    {
      name: 'go_router',
      repo: 'flutter/packages',
      repoUrl: 'https://github.com/flutter/packages/tree/main/packages/go_router',
      sha: '8783af41acdbd89dd3acb44f76988c6e45363de6',
      packagePath: 'packages/go_router',
    },
    {
      name: 'wonderous',
      repo: 'gskinnerTeam/flutter-wonderous-app',
      repoUrl: 'https://github.com/gskinnerTeam/flutter-wonderous-app',
      sha: '30ccc36a276223ebbb85dbb290d6ff2facf001ed',
      packagePath: '.',
      suiteNote: 'No test/*_test.dart directory; format exits 1 (changes needed) and analyze exits 1 (35 diagnostics) on both tools.',
    },
    {
      name: 'gallery',
      repo: 'flutter/gallery',
      repoUrl: 'https://github.com/flutter/gallery',
      sha: 'd12640d4b08ee6e706fd8c64a83fba0620c9aa8d',
      packagePath: '.',
      suiteNote: '687 analyzer diagnostics (exit 1); tests fail to compile on Flutter 3.50.1 (2 successes, 5 errors) on both tools.',
    },
    {
      name: 'lottie',
      repo: 'xvrh/lottie-flutter',
      repoUrl: 'https://github.com/xvrh/lottie-flutter',
      sha: 'ccd33cf015f07f546a8ba96cba969a459ecd2bbd',
      packagePath: '.',
      suiteNote: '1,583 test successes and 34 golden-image errors per run (exit 1) on both tools.',
    },
    {
      name: 'flutter_svg',
      repo: 'flutter/packages',
      repoUrl: 'https://github.com/flutter/packages/tree/main/third_party/packages/flutter_svg',
      sha: '6944234080980b32f2c12afb98b693d3a55a01e7',
      packagePath: 'third_party/packages/flutter_svg',
    },
    {
      name: 'samples',
      repo: 'flutter/samples',
      repoUrl: 'https://github.com/flutter/samples/tree/main/testing_app',
      sha: 'a5bccd247163b1017d2eb9320cf3b94a95ccfb5e',
      packagePath: 'testing_app',
    },
  ];

  const format = buildFormatRows(
    records,
    projectOrder,
    new Set(['provider', 'flutter_hooks', 'flutter_bloc', 'gallery']),
  );
  const analyze = buildAnalyzeRows(
    records,
    projectOrder,
    new Set(['go_router']),
    'Headline uses 5 cache-cleared cold runs (14.75s initial + 4 supplemental runs: 14.56, 15.71, 16.04, 17.19s → median 15.71s, 1.01×). Initial single run alone was 14.75s (0.95×).',
  );
  const test = buildTestRows(records, projectOrder, new Set(['gallery']), {
    wonderous: 'Wonderous has no test/*_test.dart; the harness skips tests (not a measured hand-off).',
    gallery:
      "Gallery's tests do not compile on Flutter 3.50.1 (flutter_gen/gen_l10n & google_fonts errors); dartgo compiles once then hands off to flutter test.",
  });

  const parity = [
    { project: 'provider', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '7/7', testExits: '0/0', normalizedTestRecords: '280/280, 280/280, 280/280' },
    { project: 'flutter_hooks', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '224/224, 224/224, 224/224' },
    { project: 'flutter_bloc', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '10/10', testExits: '0/0', normalizedTestRecords: '94/94, 94/94, 94/94' },
    { project: 'go_router', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '482/482, 482/482, 482/482' },
    { project: 'wonderous', formatExits: '1/1', analyzeExits: '1/1', diagnosticLines: '35/35', testExits: 'not run', normalizedTestRecords: 'not run' },
    { project: 'gallery', formatExits: '0/0', analyzeExits: '1/1', diagnosticLines: '687/687', testExits: '1/1', normalizedTestRecords: '7/7, 7/7, 7/7', note: '2 successes, 5 compile/eval errors per run' },
    { project: 'lottie', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '1/1', normalizedTestRecords: '1617/1617, 1617/1617, 1617/1617', note: '1,583 successes, 34 golden mismatches' },
    { project: 'flutter_svg', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '95/95, 95/95, 95/95' },
    { project: 'samples', formatExits: '0/0', analyzeExits: '0/0', diagnosticLines: '0/0', testExits: '0/0', normalizedTestRecords: '9/9, 9/9, 9/9' },
  ];

  const handoffs = [
    {
      project: 'provider',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 2.12, below 3.7), which is not ported',
    },
    {
      project: 'flutter_hooks',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: example/lib/custom_hook_function.dart uses the short style (language version 3.6, below 3.7), which is not ported',
    },
    {
      project: 'flutter_bloc',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 3.0, below 3.7), which is not ported',
    },
    {
      project: 'go_router',
      command: 'analyze',
      occurrences: 5,
      files: ['analyze-dartgo-1.stderr', 'analyze-dartgo-2.stderr', 'analyze-dartgo-3.stderr', 'analyze-dartgo-4.stderr', 'analyze-dartgo-5.stderr'],
      stderrLine: 'dartgo analyze: handing off to flutter analyze: fix_data YAML is not ported yet',
    },
    {
      project: 'gallery',
      command: 'format',
      occurrences: 6,
      files: ['format-dartgo-0.stderr', 'format-dartgo-1.stderr', 'format-dartgo-2.stderr', 'format-dartgo-3.stderr', 'format-dartgo-4.stderr', 'format-dartgo-5.stderr'],
      stderrLine: 'dartgo: handing off to dart format: lib/codeviewer/code_displayer.dart uses the short style (language version 3.1, below 3.7), which is not ported',
    },
    {
      project: 'gallery',
      command: 'test',
      occurrences: 3,
      files: ['test-dartgo-1.stderr', 'test-dartgo-2.stderr', 'test-dartgo-3.stderr'],
      stderrLine: 'dartgo test: handing the run to flutter test: compile of /home/user/work/out/rc1/gallery/.dart_tool/dartgo_test/child0.dart failed:',
    },
  ];

  const galleryAnalyzeRow = analyze.find((r) => r.project === 'gallery');
  const galleryDiagnostics = {
    repeatedColdSamples: galleryAnalyzeRow.coldStock.samples.map((s) => s.seconds),
    repeatedColdMedian: galleryAnalyzeRow.coldStock.median,
    repeatedColdMin: galleryAnalyzeRow.coldStock.min,
    repeatedColdMax: galleryAnalyzeRow.coldStock.max,
    vsRepeatedColdSpeedup: galleryAnalyzeRow.vsColdSpeedup,
    conclusion:
      'Repeated cold ranges overlap substantially (14.56–17.19s vs 15.02–17.25s) and medians differ by 1% (1.01×), so a slowdown vs cold stock is inconclusive. Against warm stock (1.050s), dartgo (15.540s) is 0.07×.',
    phaseRuns: [
      {
        label: 'Phase timings + CPU profile',
        command: 'DARTGO_PHASE_TIMINGS=1 DARTGO_CPUPROFILE=<path> dartgo analyze --no-pub',
        loadWall: '159.37ms',
        linkWall: '13.076s',
        analysisWall: '15.887s',
        reportedWall: '29.1s',
        gnuTimeWallSeconds: 29.42,
        gnuTimePeakKiB: 3870536,
        issuesFound: 687,
      },
      {
        label: 'Phase timings only',
        command: 'DARTGO_PHASE_TIMINGS=1 dartgo analyze --no-pub',
        loadWall: '334.79ms',
        linkWall: '5.558s',
        analysisWall: '14.269s',
        reportedWall: '20.2s',
        gnuTimeWallSeconds: 20.30,
        gnuTimePeakKiB: 4283860,
        issuesFound: 687,
      },
    ],
    cpuProfileMeta: {
      duration: '29.15s',
      totalSamples: '63.47s (217.72%)',
      droppedNote: 'Showing 43.92s (69.20%); dropped 2,922 nodes (cum <= 0.32s).',
      interpretation:
        'Load is small; linkContext (5.56s) and per-library analysis (14.27s) dominate. 8.90% flat samples in runtime.memclrNoHeapPointers and 23.57% cumulative in runtime.scanSpan point to allocation and GC overhead rather than startup.',
    },
    cpuProfileTop: [
      { flat: '5.65s', flatPercent: '8.90%', sumPercent: '8.90%', cum: '5.65s', cumPercent: '8.90%', symbol: 'runtime.memclrNoHeapPointers' },
      { flat: '4.36s', flatPercent: '6.87%', sumPercent: '15.77%', cum: '9.98s', cumPercent: '15.72%', symbol: 'runtime.tryDeferToSpanScan' },
      { flat: '4.23s', flatPercent: '6.66%', sumPercent: '22.44%', cum: '4.23s', cumPercent: '6.66%', symbol: 'runtime.spanClass.sizeclass (inline)' },
      { flat: '2.22s', flatPercent: '3.50%', sumPercent: '25.93%', cum: '2.24s', cumPercent: '3.53%', symbol: 'internal/runtime/gc/scan.scanSpanPackedAVX512' },
      { flat: '2.09s', flatPercent: '3.29%', sumPercent: '29.23%', cum: '2.09s', cumPercent: '3.29%', symbol: 'runtime.memmove' },
      { flat: '1.63s', flatPercent: '2.57%', sumPercent: '31.79%', cum: '1.63s', cumPercent: '2.57%', symbol: 'runtime.heapSetTypeSmallHeader (inline)' },
      { flat: '1.27s', flatPercent: '2.00%', sumPercent: '33.80%', cum: '3.99s', cumPercent: '6.29%', symbol: 'runtime.scanObjectsSmall' },
      { flat: '1.17s', flatPercent: '1.84%', sumPercent: '35.64%', cum: '1.20s', cumPercent: '1.89%', symbol: 'runtime.(*mspan).moveInlineMarks' },
      { flat: '1.05s', flatPercent: '1.65%', sumPercent: '37.29%', cum: '14.96s', cumPercent: '23.57%', symbol: 'runtime.scanSpan' },
      { flat: '1.02s', flatPercent: '1.61%', sumPercent: '38.90%', cum: '1.27s', cumPercent: '2.00%', symbol: 'runtime.(*itabTableType).find' },
    ],
  };

  return {
    id: 'v020rc1',
    tag: 'v0.2.0-rc1',
    label: 'v0.2.0-rc1 (Flutter 3.50.1 · Previous)',
    sdkTarget: {
      flutter: '3.50.1',
      dart: '3.14.0',
      dartStyle: '3.1.14',
    },
    sourceFile,
    recordCount: records.length,
    measuredPairCount: 114,
    summaryBullets: [
      'Correctness: in all 114 measured pairs dartgo exited with the same code as stock; analyzer diagnostics and normalized test results were identical.',
      'Analyze: 1.7× to 2.1× faster than a cold flutter analyze on seven of eight natively analyzed projects (flutter_bloc 0.84×, gallery 1.01×); slower than a warm one on most. Needs 1.3 to 4.4 GiB peak RSS.',
      'Test: first run in a fresh checkout is 0.7× to 1.3× the speed of flutter test; repeat runs (runs 2–3) are 1.2× to 2.4× faster (lottie 0.95×).',
      'Format: 1.7× to 2.4× faster on tall-style code; pre-3.7 short-style packages hand off to dart format (~0.02–0.03s overhead).',
    ],
    machine: {
      os: 'Ubuntu 24.04.4 LTS',
      kernel: 'Linux 6.8.0-117-generic x86_64 (KVM VM)',
      cpu: 'AMD EPYC (family 26, model 2)',
      vcpus: 4,
      ramKiB: 8130932,
      ramGiB: 7.75,
      swap: '2 GiB',
      goVersion: '1.27.0',
      flutterSha: 'ae9b586f34a8443573f82ef57c3bf914a908cbf7',
      engineSha: '4d35714800b9266b6693a58e1225ecd7e9e45ed7',
      dartgoVersionOutput: 'dartgo v0.2.0-rc1 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)',
      binarySha256: 'ad88151bd9809eb31dc84b6a90b6452c576988cbd0c48d36398094fe515f984b',
    },
    methodology: {
      summary:
        'Sequential single-project runs via tool/bench-public.sh on a 4-vCPU Linux VM with 600s timeouts and analytics disabled.',
      formatProtocol: 'One unrecorded warm-up pair, followed by 5 alternating dart format / dartgo format pairs.',
      analyzeProtocol:
        'One cold flutter analyze after deleting ~/.dartServer (5 total cold runs on gallery), 3 unmeasured stock warm-ups, then 5 alternating warm-stock / dartgo pairs.',
      testProtocol: '3 alternating flutter test / dartgo test pairs at -j 2 with JSON file reporter.',
      reproduceSnippet:
        'git clone --depth 1 https://github.com/rrousselGit/provider\n(cd provider/packages/provider && flutter pub get)\nRESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider',
      caveats: [
        'v0.2.0 adds correctness fixes on top of v0.2.0-rc1 with no performance changes.',
        'Cold removes ~/.dartServer only, not OS page or pub caches; stock test runs first and can warm shared artifacts.',
        'RSS is maximum observed peak MiB across measured runs via GNU time (including child processes / hand-offs), not Go heap size.',
        'dnfield/flutter_svg lacked the pinned SHA; measurements use the documented flutter/packages/third_party/packages/flutter_svg checkout.',
      ],
    },
    projects,
    format,
    analyze,
    test,
    parity,
    handoffs,
    galleryDiagnostics,
    corrections: [
      'v0.2.0-rc1 ran on a faster KVM host than v0.3.0 (stock commands ran ~1.5× faster here). Compare speed-up ratios rather than raw wall seconds between v0.2.0-rc1 and v0.3.0.',
    ],
  };
}

function buildV010Dataset() {
  const sourceFile = 'docs/benchmarks/v0.1.0-linux.jsonl';
  const records = readJsonl(sourceFile);

  const projectOrder = [
    'provider',
    'wonderous',
    'localsend',
    'flutter_hooks',
    'flutter_bloc',
    'gitjournal',
    'gallery',
    'go_router',
  ];

  const projects = [
    {
      name: 'go_router',
      repo: 'flutter/packages',
      repoUrl: 'https://github.com/flutter/packages/tree/main/packages/go_router',
      sha: '8783af41',
      packagePath: 'packages/go_router',
      dartFilesLib: 24,
      dartFilesTest: 36,
    },
    {
      name: 'flutter_bloc',
      repo: 'felangel/bloc',
      repoUrl: 'https://github.com/felangel/bloc',
      sha: '3a123e21',
      packagePath: 'packages/flutter_bloc',
      dartFilesLib: 10,
      dartFilesTest: 9,
    },
    {
      name: 'provider',
      repo: 'rrousselGit/provider',
      repoUrl: 'https://github.com/rrousselGit/provider',
      sha: '3ed4c6d6',
      packagePath: 'packages/provider',
      dartFilesLib: 14,
      dartFilesTest: 20,
    },
    {
      name: 'flutter_hooks',
      repo: 'rrousselGit/flutter_hooks',
      repoUrl: 'https://github.com/rrousselGit/flutter_hooks',
      sha: '1c478218',
      packagePath: 'packages/flutter_hooks',
      dartFilesLib: 29,
      dartFilesTest: 46,
    },
    {
      name: 'localsend',
      repo: 'localsend/localsend',
      repoUrl: 'https://github.com/localsend/localsend',
      sha: '44f48f18',
      packagePath: 'app',
      dartFilesLib: 280,
      dartFilesTest: 30,
    },
    {
      name: 'wonderous',
      repo: 'gskinnerTeam/flutter-wonderous-app',
      repoUrl: 'https://github.com/gskinnerTeam/flutter-wonderous-app',
      sha: '30ccc36a',
      packagePath: '.',
      dartFilesLib: 193,
      dartFilesTest: 0,
    },
    {
      name: 'gitjournal',
      repo: 'GitJournal/gitjournal',
      repoUrl: 'https://github.com/GitJournal/gitjournal',
      sha: 'c8a67e09',
      packagePath: '.',
      dartFilesLib: 235,
      dartFilesTest: 43,
    },
    {
      name: 'gallery',
      repo: 'flutter/gallery',
      repoUrl: 'https://github.com/flutter/gallery',
      sha: 'd12640d4',
      packagePath: '.',
      dartFilesLib: 237,
      dartFilesTest: 8,
    },
  ];

  const format = buildFormatRows(
    records,
    projectOrder,
    new Set(['gallery', 'gitjournal', 'provider', 'flutter_hooks', 'flutter_bloc']),
  );
  const analyze = buildAnalyzeRows(records, projectOrder, new Set(['go_router']), undefined);
  const test = buildTestRows(records, projectOrder, new Set(['gitjournal', 'gallery']), {
    wonderous: 'Wonderous has no tests.',
    gitjournal: 'Test suite does not compile on Flutter 3.47.8; dartgo compiles once then hands off to flutter test.',
    gallery: 'Test suite does not compile on Flutter 3.47.8; dartgo compiles once then hands off to flutter test.',
  });

  return {
    id: 'v010',
    tag: 'v0.1.0',
    label: 'v0.1.0 (Flutter 3.47.8 · Baseline)',
    sdkTarget: {
      flutter: '3.47.8',
      dart: '3.13.7',
    },
    sourceFile,
    recordCount: records.length,
    measuredPairCount: 101,
    summaryBullets: [
      'Measured on Flutter 3.47.8 (Dart 3.13.7) across 8 public Flutter projects (210 raw JSONL records).',
      'Format: 2.3× to 2.4× faster on tall-style projects (wonderous, go_router, localsend); pre-3.7 projects hand off.',
      'Analyze: 1.1× to 2.7× faster than cold flutter analyze; go_router handed off due to fix_data YAML.',
      'Test: 0.8× to 1.4× on first run and 1.8× to 2.6× on repeat runs (excluding failing compile hand-offs gitjournal and gallery).',
    ],
    machine: {
      os: 'Ubuntu 24.04',
      kernel: 'Linux x86_64 (KVM VM)',
      cpu: 'AMD EPYC',
      vcpus: 4,
      ramKiB: 8178892,
      ramGiB: 7.8,
      swap: 'unknown',
      goVersion: '1.27',
    },
    methodology: {
      summary:
        'Sequential runs via tool/bench-public.sh on a 4-vCPU Linux VM with Flutter 3.47.8 (rc2 for first 5 projects, rc3 for localsend, gitjournal, gallery).',
      formatProtocol: '1 warm-up pair, then 5 alternating dart format / dartgo format pairs.',
      analyzeProtocol:
        '1 cold flutter analyze after deleting ~/.dartServer, then 5 alternating flutter analyze / dartgo analyze pairs (without unmeasured warm-ups beforehand).',
      testProtocol: '3 alternating flutter test / dartgo test pairs at -j 2 with no warm-up.',
      reproduceSnippet:
        'git clone --depth 1 https://github.com/rrousselGit/provider\n(cd provider/packages/provider && flutter pub get)\nRESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider',
      caveats: [
        'Historical baseline targeting Flutter 3.47.8 (Dart 3.13.7).',
      ],
    },
    projects,
    format,
    analyze,
    test,
    parity: [],
    handoffs: [],
    corrections: [
      'Warm flutter analyze runs in v0.1.0-linux.jsonl were taken immediately after cold without unmeasured warm-ups, while the analysis server cache was still filling.',
      'The original v0.1.0 test speed-up headline (1.8× to 2.8×) was the median of all runs (mostly repeat runs); first-run speed-up was 0.8× to 1.4×.',
    ],
  };
}

function stripCodeBlocks(body) {
  const out = [];
  let inFence = false;
  for (const line of body.replace(/\r\n?/g, '\n').split('\n')) {
    if (line.trimStart().startsWith('```')) {
      inFence = !inFence;
      continue;
    }
    if (!inFence) out.push(line);
  }
  return out.join('\n');
}

export function parseReleaseHighlights(body) {
  if (!body) return [];
  const bullets = [];
  // Code blocks hold "- uses:" lines that are not highlights.
  for (const line of stripCodeBlocks(body).split('\n')) {
    const trimmed = line.trim();
    if (trimmed.startsWith('- ')) {
      bullets.push(trimmed.slice(2).replace(/`/g, '').trim());
    }
  }
  return bullets.slice(0, 6);
}

export function parseReleaseHeadline(body, tag) {
  if (!body) return `Release ${tag}`;
  const paragraphs = stripCodeBlocks(body)
    .split(/\n\s*\n/)
    .map((p) => p.trim())
    .filter((p) => p && !/^#{1,6}\s/.test(p) && !/^[-*]\s/.test(p));
  const first = paragraphs[0]?.replace(/\*\*/g, '').replace(/`/g, '').trim();
  return first || `Release ${tag}`;
}

export function detectAssetPlatform(name) {
  if (name === 'checksums.txt') return 'SHA-256 checksums';
  if (name.includes('darwin-arm64')) return 'macOS arm64';
  if (name.includes('darwin-amd64')) return 'macOS x86-64';
  if (name.includes('linux-arm64')) return 'Linux arm64';
  if (name.includes('linux-amd64')) return 'Linux x86-64';
  return undefined;
}

export function detectSdkTarget(tag, body) {
  if (tag === 'v0.5.3' || tag.startsWith('v0.6.')) {
    return { flutter: '3.50.0–3.50.4', dart: '3.14.0–3.14.4', dartStyle: '3.1.14' };
  }
  if (tag.startsWith('v0.5.') || tag.startsWith('v0.4.') || tag.startsWith('v0.3.') || tag.startsWith('v0.2.')) {
    return { flutter: '3.50.1', dart: '3.14.0', dartStyle: '3.1.14' };
  }
  if (tag === 'v0.1.0') {
    return { flutter: '3.47.8', dart: '3.13.7' };
  }
  if (tag.startsWith('v0.1.')) {
    return { flutter: '3.47.8–3.47.9', dart: '3.13.7' };
  }
  const flutterMatch = body?.match(/Flutter\s+([0-9]+\.[0-9]+\.[0-9]+(?:\s*(?:to|–|-)\s*[0-9]+\.[0-9]+\.[0-9]+)?)/i);
  const dartMatch = body?.match(/Dart\s+([0-9]+\.[0-9]+\.[0-9]+(?:\s*(?:to|–|-)\s*[0-9]+\.[0-9]+\.[0-9]+)?)/i);
  const norm = (m) => m[1].replace(/\s*(?:to|–|-)\s*/, '–');
  return {
    flutter: flutterMatch ? norm(flutterMatch) : '3.50.0–3.50.4',
    dart: dartMatch ? norm(dartMatch) : '3.14.0–3.14.4',
  };
}

function parseSemver(tag) {
  const m = /^v?(\d+)\.(\d+)\.(\d+)(?:-([^+]+))?(?:\+.*)?$/.exec(tag);
  return m ? [Number(m[1]), Number(m[2]), Number(m[3]), m[4] ?? ''] : null;
}

export function newestFirst(a, b) {
  const pa = parseSemver(a.tag_name);
  const pb = parseSemver(b.tag_name);
  if (pa && pb) {
    for (let i = 0; i < 3; i++) {
      if (pa[i] !== pb[i]) return pb[i] - pa[i];
    }
    if (!pa[3] !== !pb[3]) return pa[3] ? 1 : -1;
    return pb[3].localeCompare(pa[3], 'en', { numeric: true });
  }
  return b.tag_name.localeCompare(a.tag_name, 'en', { numeric: true });
}

export function visibleReleases(apiReleases) {
  // By version, not by date: a fix for an old Flutter can come out after a newer release.
  return apiReleases.filter((r) => !r.draft && !r.prerelease).sort(newestFirst);
}

export function mapGitHubRelease(r, index, existing) {
  return {
    tag: r.tag_name,
    name: r.name || `dartgo ${r.tag_name}`,
    publishedAt: r.published_at || r.created_at || '',
    htmlUrl: r.html_url || '',
    isLatest: index === 0,
    sdkTarget: existing?.sdkTarget || detectSdkTarget(r.tag_name, r.body),
    headline: existing?.headline || parseReleaseHeadline(r.body, r.tag_name),
    highlights: existing?.highlights || parseReleaseHighlights(r.body),
    actionsSnippet: existing?.actionsSnippet || `- uses: codenameakshay/dartgo@${r.tag_name}`,
    installSnippet:
      existing?.installSnippet ||
      `curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | DARTGO_VERSION=${r.tag_name} sh`,
    body: r.body || existing?.body || '',
    assets: (r.assets || []).map((a) => ({
      name: a.name,
      sizeBytes: a.size,
      downloadUrl: a.browser_download_url,
      platform: detectAssetPlatform(a.name),
    })),
  };
}

async function loadReleases() {
  const snapshotPath = path.join(DATA_DIR, 'releases.snapshot.json');
  const snapshot = JSON.parse(fs.readFileSync(snapshotPath, 'utf8'));
  const snapshotByTag = new Map(snapshot.map((r) => [r.tag, r]));

  const shouldFetch = process.env.FETCH_GITHUB === '1' || process.env.GITHUB_ACTIONS === 'true';
  if (!shouldFetch) {
    return snapshot;
  }

  const headers = {
    Accept: 'application/vnd.github+json',
    'User-Agent': 'dartgo-site-generator',
  };
  if (process.env.GITHUB_TOKEN) {
    headers.Authorization = `Bearer ${process.env.GITHUB_TOKEN}`;
  }

  try {
    const res = await fetch('https://api.github.com/repos/codenameakshay/dartgo/releases?per_page=100', {
      headers,
      signal: AbortSignal.timeout(10000),
    });
    if (!res.ok) {
      throw new Error(`GitHub releases API returned ${res.status}`);
    }
    const apiReleases = await res.json();
    if (!Array.isArray(apiReleases)) {
      throw new Error('GitHub releases API returned non-array payload');
    }
    const visible = visibleReleases(apiReleases);
    if (visible.length === 0) {
      return snapshot;
    }

    return visible.map((r, index) => mapGitHubRelease(r, index, snapshotByTag.get(r.tag_name)));
  } catch (err) {
    console.warn(`[generate-data] Falling back to releases.snapshot.json (${err.message})`);
    return snapshot;
  }
}

async function main() {
  const v030 = buildV030Dataset();
  const v040 = buildV040Dataset(v030);
  const v050 = buildCachedDataset(v030, V050);
  const v060 = buildCachedDataset(v030, V060);
  const v020rc1 = buildV020Dataset();
  const v010 = buildV010Dataset();
  const commands = JSON.parse(fs.readFileSync(path.join(DATA_DIR, 'commands.json'), 'utf8'));
  const updates = JSON.parse(fs.readFileSync(path.join(DATA_DIR, 'updates.snapshot.json'), 'utf8'));
  const releases = await loadReleases();

  const latestTag = releases.find((r) => r.isLatest)?.tag || releases[0]?.tag || 'v0.6.0';

  const output = {
    generatedAt: new Date().toISOString(),
    repoUrl: REPO_URL,
    latestTag,
    supportedSdk: {
      flutter: '3.50.4',
      flutterRange: '3.50.0–3.50.4',
      dart: '3.14.4',
      dartRange: '3.14.0–3.14.4',
      dartStyle: '3.1.14',
      goMin: '1.27+',
      platforms: ['macOS arm64', 'macOS x86-64', 'Linux arm64', 'Linux x86-64'],
      previousReleaseFor347: 'v0.1.4',
      unsupportedNote:
        'With any other Dart SDK, dartgo analyze, dartgo format, and dartgo test hand every run to the stock tools so output and exit codes stay identical.',
    },
    benchmarks: {
      v060,
      v050,
      v040,
      v030,
      v020rc1,
      v010,
    },
    commands,
    releases,
    updates,
  };

  const outPath = path.join(DATA_DIR, 'generated.json');
  fs.writeFileSync(outPath, JSON.stringify(output, null, 2) + '\n', 'utf8');

  console.log(
    `[generate-data] Wrote ${path.relative(REPO_DIR, outPath)} (${v060.recordCount} v0.6.0 records, ${v050.recordCount} v0.5.0 records, ${v040.recordCount} v0.4.0 records, ${v030.recordCount} v0.3.0 records, ${v020rc1.recordCount} v0.2.0-rc1 records, ${v010.recordCount} v0.1.0 records, ${releases.length} releases, ${updates.length} PR updates)`,
  );
}

if (process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href) {
  main().catch((err) => {
    console.error(err);
    process.exit(1);
  });
}
