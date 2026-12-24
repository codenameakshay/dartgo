# Benchmarks

dartgo against the stock commands on nine public Flutter projects, on Flutter 3.50.1
(Dart 3.14.0). Every number here was measured, with the published dartgo v0.6.0 binary. The
raw runs are in [benchmarks/v0.6.0-linux.jsonl](benchmarks/v0.6.0-linux.jsonl), and those of
unchanged projects and edits, in milliseconds, in
[benchmarks/v0.6.0-edit-linux.jsonl](benchmarks/v0.6.0-edit-linux.jsonl).

This is the same 4-core Linux **arm64** host as the v0.5.0 run, whose raw runs are in
[benchmarks/v0.5.0-linux.jsonl](benchmarks/v0.5.0-linux.jsonl).

In short:

- **Correctness:** in all 222 measured pairs dartgo exited with the same code as the
  stock command, and format and analyze output was identical, with and without dartgo's
  caches. Normalized test results were identical on seven of the eight projects with tests.
  On gallery, stock reported one more record in all three runs, a timing-dependent error
  on the loading test of its first file (see Test).
- **After an edit:** a comment line in the largest file of `lib/` takes `dartgo analyze` 33 to
  148 ms on eight projects, 18x to 73x faster than `flutter analyze`. On gallery, whose
  largest file is 50,527 lines of generated code, it takes 5.2 s against 5.9 s. In the first
  file of `lib/`, which is small in all nine, it takes 24 to 77 ms (34x to 88x faster).
- **Nothing changed:** `dartgo analyze` and `dartgo format` take 4 to 7 ms when the output
  does not go to a terminal. On a terminal, `dartgo analyze` takes 6 to 11 ms, and 73 ms on
  gallery, which prints 687 diagnostics.
- **Test:** on the first run in a fresh checkout dartgo is faster than `flutter test` on
  seven of the eight projects with tests (1.06x to 1.94x); gallery (0.80x) is slower. On
  repeat runs it is faster on all eight (1.09x to 4.27x).
- **Analyze:** with its cache off, as in a CI job without a restored cache, dartgo is
  2.80x to 5.28x faster than a cold `flutter analyze` on all nine projects, and slower
  than a warm one (0.26x to 0.83x).
- **Format:** with its cache off, 3.3x to 4.7x faster on code in the current style
  (samples: 0.10 s against 0.01 s). On the four projects in the pre-3.7 style, which v0.5.0
  handed to `dart format`, it is 4.9x faster on gallery, and more on the three small ones,
  whose times are too short for an exact ratio.

## Machine, build and method

- Ubuntu 24.04.5 LTS, Linux 7.0.0-1017-oracle aarch64, Oracle Cloud VM. CPU: Neoverse-N1. `nproc`: **4**. RAM: **24,548,032 KiB** (23.4 GiB). The host is shared: before each project the run waited until the one-minute load was 1.5 or less (waits of up to 90 seconds).
- Flutter **3.50.1**, framework `ae9b586f34a8443573f82ef57c3bf914a908cbf7`, engine revision `4d35714800`; Dart **3.14.0** (linux_arm64). Analytics disabled using `flutter config --no-analytics`.
- Binary: `dartgo-linux-arm64.tar.gz` of the [v0.6.0 release](https://github.com/codenameakshay/dartgo/releases/tag/v0.6.0), built from commit `3143e886a`. `dartgo version`: `dartgo v0.6.0 (fast path for Dart SDK 3.14.0 to 3.14.4, dart_style 3.1.14)`. Binary SHA-256: `2aa5c3220c29bbe4eb131acedaa047bf5725fa6d5417427c924312fa78adbd6c`. v0.5.0, for comparison in the edit runs: the binary of the v0.5.0 run (SHA-256 `230f464a…`).

```sh
git clone --depth 1 -b 3.50.1 https://github.com/flutter/flutter.git ~/flutter-3.50.1
export PATH="$HOME/bin:$HOME/flutter-3.50.1/bin:$PATH"
flutter config --no-analytics
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | DARTGO_VERSION=v0.6.0 DARTGO_BIN=$HOME/bin sh
export DARTGO_SDK="$HOME/flutter-3.50.1/bin/cache/dart-sdk"
export CI=true FLUTTER_SUPPRESS_ANALYTICS=true
# For each checkout, sequentially:
rm -rf ~/.cache/dartgo   # no dartgo cache from an earlier project
flutter pub get
RESULTS="$HOME/work/results.jsonl" bash tool/bench-public.sh <label> <package-dir>
# Then, after all of them, for each checkout:
RESULTS="$HOME/work/edit.jsonl" python3 tool/bench-edit.py <label> <package-dir> v0.6.0=$HOME/bin/dartgo
```

dartgo keeps caches for format and analyze, so the harness times dartgo two ways. The paired
runs set `DARTGO_NO_CACHE=1`, which is what a CI job sees without a restored cache. Then one
`fill` run writes the cache, and five `cached` runs time unchanged repeats. The harness sets
`DARTGO_NO_DAEMON=1`, so no resident analyze worker outlives a run. In detail: one unrecorded
format warm-up per tool, then five alternating format pairs; one stock analyze after
deleting `~/.dartServer`, three unmeasured stock warm-ups, then five alternating
warm-stock/dartgo analyze pairs; three alternating test pairs at `-j 2`, with a JSON
file reporter. `analyze` and `test` run with `--no-pub` in both tools. Each timed command
has a 600-second timeout. No timeout occurred.
Projects and commands never ran concurrently.

GNU time is too coarse for the cached runs, so `tool/bench-edit.py` measures those in
milliseconds, in a second session. It runs 20 unchanged repeats without the worker: format,
analyze, and analyze with its output on a (pseudo) terminal. Then it runs `dartgo analyze` 10
times with the worker on, each after a new comment line at the end of the first file in
`lib/`, and the same for the largest file. `flutter analyze` gets five such edits per file.
Each series starts with two or three unmeasured runs. `analyze` runs with `--no-pub`. The
output of these runs was not compared, but the exit codes were the same in every run.

The run had its own home and cache folders. dartgo's cache was deleted before each project, so each project's first test run
starts without dartgo's global cache, as on a fresh CI runner.

“Cold” means only the analyzer server cache was removed, not OS/page/pub caches. Test run 1 includes compilation, but stock always runs first and can warm shared artifacts for dartgo. Test runs 2–3 reuse each tool's own caches. Warm test medians have only two samples. Rows below show median seconds **[min–max]**; cold/run-1/fill rows are single samples. Speed-up = stock / dartgo, so below 1× means dartgo is slower. GNU time reports whole hundredths of a second, so cached times of 0.00 to 0.01 s mean 10 ms or less, and cached speed-ups are lower bounds computed with 0.01 s. RSS is the **maximum observed peak MiB** of dartgo across the indicated measured runs, including child processes/delegation as captured by GNU time, not Go heap size.

Project-start one-minute loads ranged 0.93–1.29 during the sweep. Alternating pairs reduce, but do not eliminate, host/cache noise. Small gaps inside the observed spread are inconclusive.

## Pinned projects and setup

| Label | GitHub repository | Exact revision | Package |
|---|---|---|---|
| provider | rrousselGit/provider | `3ed4c6d6b1700c08256f25a034bb93f943bd7236` | `packages/provider` |
| flutter_hooks | rrousselGit/flutter_hooks | `1c47821832bdc45a04b61248d99725e9f45690b7` | `packages/flutter_hooks` |
| flutter_bloc | felangel/bloc | `3a123e219e9e6cc21483acece82d49504119cd70` | `packages/flutter_bloc` |
| go_router | flutter/packages | `8783af41acdbd89dd3acb44f76988c6e45363de6` | `packages/go_router` |
| wonderous | gskinnerTeam/flutter-wonderous-app | `30ccc36a276223ebbb85dbb290d6ff2facf001ed` | `.` |
| gallery | flutter/gallery | `d12640d4b08ee6e706fd8c64a83fba0620c9aa8d` | `.` |
| lottie | xvrh/lottie-flutter | `ccd33cf015f07f546a8ba96cba969a459ecd2bbd` | `.` |
| flutter_svg | flutter/packages | `6944234080980b32f2c12afb98b693d3a55a01e7` | `third_party/packages/flutter_svg` |
| samples | flutter/samples | `a5bccd247163b1017d2eb9320cf3b94a95ccfb5e` | `testing_app` |

Each repository was cloned with `--depth 1`, then the exact SHA was fetched with `git fetch --depth 1 origin <SHA>` and checked out detached. `flutter pub get` changed lockfiles in Wonderous, Gallery and Lottie, and added analyzer exclusions in provider and Gallery. Those changes were kept for both tools and are not part of this repository.

## Edits and unchanged projects (milliseconds)

`analyze` after a new comment line in the **largest file** of `lib/`, worker running, median
**[min–max]**:

| Project | Edited file | Lines | flutter analyze | dartgo v0.5.0 | dartgo v0.6.0 | vs flutter |
|---|---|---:|---:|---:|---:|---:|
| provider | `lib/src/inherited_provider.dart` | 985 | 2419.3 [2405.3–2543.3] | 769.5 [759.1–1019.5] | 107.9 [103.8–111.3] | 22× |
| flutter_hooks | `lib/src/framework.dart` | 653 | 2187.7 [2133.3–2213.8] | 623.3 [595.1–946.5] | 57.8 [56.7–58.8] | 38× |
| flutter_bloc | `lib/src/bloc_listener.dart` | 222 | 1769.3 [1740.0–1862.7] | 411.7 [405.7–494.2] | 36.7 [36.1–38.2] | 48× |
| go_router | `lib/src/route.dart` | 1,843 | 2450.1 [2427.3–2463.2] | 1651.0 [1422.2–2041.6] | 106.8 [105.8–109.7] | 23× |
| wonderous | `lib/l10n/app_localizations.dart` | 2,586 | 2717.5 [2695.7–2793.4] | 1960.7 [1933.2–2282.6] | 66.4 [64.7–67.9] | 41× |
| gallery | `lib/codeviewer/code_segments.dart` | 50,527 | 5856.6 [5794.7–5880.1] | 5808.2 [5594.9–6398.0] | 5176.4 [5083.2–5341.8] | 1.1× |
| lottie | `lib/src/model/layer/text_layer.dart` | 1,003 | 2723.1 [2668.8–2818.1] | 1385.4 [1371.7–1759.3] | 148.4 [136.3–241.3] | 18× |
| flutter_svg | `lib/svg.dart` | 600 | 2068.0 [2032.7–2082.6] | 537.7 [530.6–619.4] | 55.8 [55.3–57.0] | 37× |
| samples | `lib/screens/home.dart` | 81 | 2394.3 [2322.1–2405.4] | 264.3 [257.6–269.4] | 32.8 [32.5–35.9] | 73× |

The same in the **first file** of `lib/`, which often holds only exports:

| Project | Edited file | Lines | flutter analyze | dartgo v0.5.0 | dartgo v0.6.0 | vs flutter |
|---|---|---:|---:|---:|---:|---:|
| provider | `lib/provider.dart` | 73 | 2252.3 [2218.0–2275.0] | 713.9 [647.0–896.3] | 26.6 [25.9–27.2] | 85× |
| flutter_hooks | `lib/flutter_hooks.dart` | 2 | 2095.7 [2062.7–2174.0] | 451.5 [437.9–655.7] | 23.8 [23.4–25.5] | 88× |
| flutter_bloc | `lib/flutter_bloc.dart` | 19 | 1668.2 [1644.6–1697.9] | 475.1 [409.9–533.2] | 26.3 [25.8–26.9] | 63× |
| go_router | `lib/go_router.dart` | 24 | 2261.5 [2250.4–2297.0] | 1179.3 [1075.1–1414.0] | 31.8 [31.0–32.9] | 71× |
| wonderous | `lib/_tools/artifact_download_helper.dart` | 174 | 2806.6 [2749.6–2960.3] | 378.3 [371.8–629.7] | 50.0 [49.1–51.5] | 56× |
| gallery | `lib/codeviewer/code_displayer.dart` | 7 | 2773.3 [2740.6–2795.1] | 634.4 [623.8–866.1] | 75.3 [72.1–76.2] | 37× |
| lottie | `lib/lottie.dart` | 19 | 2604.3 [2578.4–2625.8] | 1502.3 [1365.0–1884.2] | 77.3 [75.9–149.5] | 34× |
| flutter_svg | `lib/flutter_svg.dart` | 1 | 1935.1 [1899.8–2060.9] | 478.0 [470.3–600.9] | 27.5 [27.1–27.9] | 70× |
| samples | `lib/main.dart` | 50 | 2302.9 [2269.6–2427.3] | 267.4 [253.8–390.1] | 29.0 [28.4–29.8] | 79× |

An edit that changes a declaration also analyzes the libraries that import it again, so it
takes longer. That is not measured here, and neither is the first edit after the worker has
exited.

Unchanged repeats, without the worker:

| Project | analyze v0.5.0 | analyze v0.6.0 | analyze on a terminal v0.5.0 | analyze on a terminal v0.6.0 | format v0.5.0 | format v0.6.0 |
|---|---:|---:|---:|---:|---:|---:|
| provider | 7.8 [7.5–8.8] | 4.1 [3.9–4.3] | 8.2 [7.7–8.5] | 6.8 [6.5–7.0] | 223.0 [215.5–276.6] | 4.2 [4.0–7.1] |
| flutter_hooks | 8.1 [7.8–8.5] | 6.9 [6.6–7.3] | 7.9 [7.7–8.2] | 6.5 [6.2–7.4] | 208.5 [206.8–211.7] | 4.1 [4.0–5.2] |
| flutter_bloc | 7.6 [7.3–8.3] | 4.1 [3.9–4.3] | 8.9 [8.5–9.4] | 7.2 [6.8–7.5] | 126.3 [124.0–128.8] | 4.0 [3.7–4.4] |
| go_router | 9.6 [9.3–10.1] | 4.4 [4.1–4.7] | 9.6 [9.1–11.6] | 7.0 [6.7–7.2] | 11.8 [10.9–12.6] | 4.3 [4.0–4.9] |
| wonderous | 11.8 [11.4–13.9] | 4.5 [4.3–4.8] | 18.0 [15.0–23.4] | 10.8 [10.2–11.1] | 12.9 [12.3–13.5] | 4.7 [4.4–5.0] |
| gallery | 17.1 [16.3–23.2] | 5.0 [4.5–10.3] | 75.5 [70.8–80.2] | 72.7 [69.3–83.2] | 4210.9 [4094.1–4446.7] | 4.8 [4.7–5.4] |
| lottie | 16.8 [16.3–22.6] | 4.6 [4.3–4.8] | 16.8 [16.2–17.8] | 7.3 [7.0–7.8] | 13.3 [12.2–16.2] | 4.7 [4.2–4.9] |
| flutter_svg | 12.2 [10.3–15.9] | 4.3 [4.0–4.8] | 12.6 [10.5–16.3] | 6.5 [6.0–6.9] | 9.9 [9.0–10.2] | 4.3 [4.0–4.5] |
| samples | 7.3 [7.1–7.8] | 4.2 [3.9–4.5] | 7.4 [6.9–8.0] | 6.0 [5.7–6.4] | 10.2 [9.2–10.4] | 4.2 [4.0–4.6] |

v0.5.0 started `dart format` for provider, flutter_hooks, flutter_bloc and gallery. On
flutter_hooks, two symbolic links keep `analyze` from recording the whole run, so v0.6.0
answers it from its cache instead ([analyze.md](analyze.md#cache)). It does the same for every
project when `analyze` prints to a terminal.

## Format (five measured pairs, then five cached runs)

| Project | Stock dart seconds | dartgo seconds, no cache | Speed-up | dartgo seconds, cached | Style | dartgo peak MiB, no cache / cached |
|---|---:|---:|---:|---:|---|---:|
| provider | 0.200 [0.19–0.21] | 0.030 [0.03–0.04] | 6.67× | 0.000 [0.00–0.00] | pre-3.7 | 44.9 / 10.4 |
| flutter_hooks | 0.200 [0.19–0.20] | 0.030 [0.03–0.04] | 6.67× | 0.000 [0.00–0.00] | pre-3.7 | 43.0 / 10.6 |
| flutter_bloc | 0.110 [0.11–0.11] | 0.010 [0.01–0.02] | 11.00× | 0.000 [0.00–0.00] | pre-3.7 | 29.5 / 10.6 |
| go_router | 0.890 [0.88–0.96] | 0.270 [0.26–0.29] | 3.30× | 0.000 [0.00–0.00] | current | 111.0 / 10.4 |
| wonderous | 0.620 [0.62–0.63] | 0.150 [0.15–0.15] | 4.13× | 0.000 [0.00–0.00] | current | 92.8 / 10.4 |
| gallery | 4.100 [4.05–4.12] | 0.840 [0.83–0.90] | 4.88× | 0.000 [0.00–0.00] | pre-3.7 | 304.2 / 10.7 |
| lottie | 0.590 [0.59–0.61] | 0.170 [0.16–0.18] | 3.47× | 0.000 [0.00–0.00] | current | 81.3 / 10.6 |
| flutter_svg | 0.140 [0.14–0.15] | 0.030 [0.03–0.03] | 4.67× | 0.000 [0.00–0.00] | current | 37.0 / 10.5 |
| samples | 0.100 [0.10–0.10] | 0.010 [0.01–0.01] | 10.00× | 0.000 [0.00–0.00] | current | 23.3 / 10.4 |

## Analyze (one cold stock, five warm-stock/dartgo pairs, then five cached runs)

| Project | Cold Flutter seconds | Warm Flutter seconds | dartgo seconds, no cache | vs cold | vs warm | dartgo fill seconds | dartgo seconds, cached | dartgo peak MiB, no cache / cached |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| provider | 17.680 | 2.160 [2.16–2.25] | 3.350 [3.29–4.31] | 5.28× | 0.64× | 3.470 | 0.000 [0.00–0.00] | 2038.0 / 16.2 |
| flutter_hooks | 14.580 | 2.030 [2.01–2.08] | 3.450 [3.16–4.08] | 4.23× | 0.59× | 3.210 | 0.000 [0.00–0.00] | 1971.6 / 16.1 |
| flutter_bloc | 9.170 | 1.700 [1.66–4.16] | 2.350 [2.07–2.60] | 3.90× | 0.72× | 2.140 | 0.000 [0.00–0.00] | 1117.9 / 16.4 |
| go_router | 16.790 | 2.280 [2.23–2.31] | 3.940 [3.76–5.31] | 4.26× | 0.58× | 3.880 | 0.000 [0.00–0.00] | 2177.0 / 17.0 |
| wonderous | 19.600 | 2.500 [2.48–2.62] | 4.310 [4.07–5.40] | 4.55× | 0.58× | 4.530 | 0.000 [0.00–0.01] | 2952.8 / 17.2 |
| gallery | 28.220 | 2.640 [2.60–2.67] | 10.080 [9.37–11.68] | 2.80× | 0.26× | 9.800 | 0.000 [0.00–0.01] | 3825.9 / 26.2 |
| lottie | 19.600 | 2.540 [2.52–2.60] | 4.420 [4.31–6.24] | 4.43× | 0.57× | 4.370 | 0.000 [0.00–0.01] | 2464.2 / 17.3 |
| flutter_svg | 10.670 | 1.890 [1.89–2.30] | 2.280 [2.21–2.44] | 4.68× | 0.83× | 2.260 | 0.000 [0.00–0.00] | 1264.8 / 16.4 |
| samples | 14.450 | 2.140 [2.03–6.69] | 3.110 [2.99–3.26] | 4.65× | 0.69× | 3.940 | 0.000 [0.00–0.00] | 1906.7 / 16.5 |

Cold Flutter is one run per project. The fill run analyzes and writes the cache. It was within
the spread of the runs with the cache off, except on samples (3.94 s against 2.99 to 3.26 s).
Cached runs print the same output from the cache.

## Test (run 1 and runs 2–3 separately)

| Project | Stock run 1 seconds | dartgo run 1 seconds | Speed-up run 1 | Stock runs 2–3 seconds | dartgo runs 2–3 seconds | Speed-up warm | dartgo peak MiB, run 1 / warm |
|---|---:|---:|---:|---:|---:|---:|---:|
| provider | 31.960 | 23.850 | 1.34× | 16.770 [16.43–17.11] | 5.945 [5.93–5.96] | 2.82× | 1144.9 / 474.4 |
| flutter_hooks | 47.690 | 24.580 | 1.94× | 32.955 [32.86–33.05] | 7.720 [7.70–7.74] | 4.27× | 1063.3 / 346.1 |
| flutter_bloc | 20.670 | 15.040 | 1.37× | 11.710 [11.66–11.76] | 4.600 [4.33–4.87] | 2.55× | 723.7 / 285.6 |
| go_router | 66.790 | 39.480 | 1.69× | 51.850 [51.77–51.93] | 20.870 [20.09–21.65] | 2.48× | 1037.5 / 539.5 |
| wonderous | not run | not run | — | not run | not run | — | — / — |
| gallery | 36.720 | 45.850 | 0.80× | 27.000 [26.75–27.25] | 24.700 [24.32–25.08] | 1.09× | 757.8 / 651.7 |
| lottie | 104.150 | 95.310 | 1.09× | 87.705 [87.30–88.11] | 76.730 [76.35–77.11] | 1.14× | 990.2 / 521.8 |
| flutter_svg | 26.150 | 22.160 | 1.18× | 16.635 [16.31–16.96] | 11.205 [11.20–11.21] | 1.48× | 738.9 / 591.4 |
| samples | 21.710 | 20.390 | 1.06× | 6.545 [6.50–6.59] | 3.550 [3.53–3.57] | 1.84× | 969.9 / 350.0 |

Gallery's first run was slower than stock (0.80×), and its repeat runs gained little (1.09×). Five of its seven test files do not compile on Flutter 3.50.1. In all three runs stock also reported an extra `Error: The Dart compiler exited unexpectedly.` on the loading test of `test/l10n_test.dart`, the first file it compiles: with `-j 2`, `theme_test.dart` failed to compile and stock shut its compiler down before `l10n_test.dart`'s suite had started. That file's test still ran and passed in both tools, and both exited 1. The error depends on timing: a separate check for the v0.5.0 run, on the same host, reproduced it with `-j 2` but not with `-j 1`. dartgo does not report it. [test.md](test.md#known-differences-from-stock) lists it. Wonderous has no `test/*_test.dart`; the harness skips its tests. Lottie runs every file in its own tester process because the files load fonts, so it gains the least.

## Correctness: every measured pair

Format and analyze output was compared line by line on stdout and stderr, after removing
only the elapsed-time text. The fill and cached
runs were compared with the stock run too. Each stock/dartgo JSON reporter pair was
normalized with `dartgo test-normalize` and compared. All comparisons include failing
exits. Test stderr was byte-identical on all 24 test pairs. Diagnostic lines: 7
(provider), 10 (flutter_bloc), 35 (wonderous) and 687 (gallery) on both tools, with and
without the cache, and none elsewhere. Normalized test records per run: 280 (provider),
224 (flutter_hooks), 94 (flutter_bloc), 482 (go_router), 1,617 (lottie), 95
(flutter_svg) and 9 (samples) on both tools; gallery 8 on stock and 7 on dartgo, as above.

| Project | Format exits stock/dartgo (all 5 + 6 cache runs) | Analyze exits stock/dartgo (all 5 + 6 cache runs; cold same) | Analyze output | Test exits stock/dartgo (all 3) | Normalized test results |
|---|---|---|---|---|---|
| provider | 0/0 | 1/1 | identical | 0/0 | identical (3 of 3) |
| flutter_hooks | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |
| flutter_bloc | 0/0 | 1/1 | identical | 0/0 | identical (3 of 3) |
| go_router | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |
| wonderous | 1/1 | 1/1 | identical | not run | not run |
| gallery | 0/0 | 1/1 | identical | 1/1 | 1 record differs (3 of 3); see Test |
| lottie | 0/0 | 0/0 | identical | 1/1 | identical (3 of 3) |
| flutter_svg | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |
| samples | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |

**All 222 measured pairs (45 format, 45 analyze and 24 test pairs, plus 54 format and 54
analyze fill and cached runs, each against its stock run) exited with the same code, with no different
analyzer output and no format output differences.**
Gallery's normalized test results differ by the one timing-dependent stock record described under Test.

Inherited failures: provider, flutter_bloc, Wonderous and Gallery have analyzer
diagnostics and exit 1. Wonderous format exits 1 on both tools (format changes needed),
cached or not. Gallery's and Lottie's tests exit 1 on both tools. Several of Gallery's
test files do not compile on Flutter 3.50.1, and Lottie has golden-image mismatches. No
failing suite was patched or rerun to replace unfavorable measurements.

dartgo handed no run to the stock commands.

## Artifacts and limitations

Raw measurements: [v0.6.0-linux.jsonl](benchmarks/v0.6.0-linux.jsonl). Each record contains project, tool, command, run, elapsed seconds, peak MiB and exit. dartgo's paired runs have numeric `run` values; its cache runs are `fill` and `cached-1` to `cached-5`. There are 345 records (9 × 33 format/analyze records plus 8 × 6 test records). [v0.6.0-edit-linux.jsonl](benchmarks/v0.6.0-edit-linux.jsonl) has 1,530 records in milliseconds: per project, 80 for each dartgo version and 10 for `flutter analyze`. Edit records also name the edited file and its number of lines. Raw output streams, reporter JSON and diffs are not part of this repository.

Timing distributions include shared-host noise and asymmetrical test caches. The v0.5.0 run was on the same host 12 days earlier, so small differences between the two runs are noise. First test runs are single samples and can differ more: stock took 20.7 s on flutter_bloc here, and 11.4 s in that run. The two dartgo versions in the edit runs were measured in the same session.

## Reproduce

```sh
git clone --depth 1 https://github.com/rrousselGit/provider
(cd provider/packages/provider && flutter pub get)
RESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider
RESULTS=edit.jsonl tool/bench-edit.py provider provider/packages/provider v0.6.0="$(command -v dartgo)"
```

`bench-public.sh` needs GNU time, so it runs on Linux. It deletes `~/.dartServer` to time the cold
`flutter analyze`, then runs 3 unmeasured analyzes to warm the cache before the warm runs.
Delete `~/.cache/dartgo` before it to time a first test run without dartgo's global cache.

## Earlier results

v0.5.0 was measured with the same harness on the same host. Its raw runs are in
[benchmarks/v0.5.0-linux.jsonl](benchmarks/v0.5.0-linux.jsonl), and the git history of
this page has its write-up. In that run dartgo's first test run was 0.86x to 1.98x the
speed of `flutter test` and its repeat runs 1.06x to 4.10x. With its cache off, it was 2.60x
to 4.29x faster than a cold `flutter analyze` on all nine projects, and 3.4x to 4.7x faster
at format on code in the current style. All 222 measured pairs matched.

v0.4.0 was measured with the same harness, without cache runs, on a 4-vCPU x86-64 Boat
VM, with the published v0.4.0 release binary. Its raw runs are in
[benchmarks/v0.4.0-linux.jsonl](benchmarks/v0.4.0-linux.jsonl), and the git history of
this page has its write-up. In that run dartgo's first test run was 0.92x to 2.06x the
speed of `flutter test` and its repeat runs 1.16x to 4.58x (Gallery 22.8x). It was 1.72x
to 3.49x faster than a cold `flutter analyze` on all nine projects, and 2.5x to 5.0x
faster at format on code in the current style. All 114 measured pairs matched.

v0.3.0 was measured with the same harness on Flutter 3.50.1, with the v0.3.0-rc2 build
(commit `04e89c8`; v0.3.0 has the same code). Its raw runs are in
[benchmarks/v0.3.0-linux.jsonl](benchmarks/v0.3.0-linux.jsonl), and the git history of
this page has its write-up. The host was slower than in the v0.4.0 run, so compare
speed-ups, not seconds. In that run dartgo's first test run was 1.01x to 2.02x the speed
of `flutter test` and its repeat runs 1.09x to 4.82x (Gallery 20.9x). It was faster than a
cold `flutter analyze` on seven of nine projects (flutter_bloc 0.91x and Gallery 0.86x
were slower), and about 2x faster at format on code in the current style.

v0.2.0 was measured with the same harness on Flutter 3.50.1; its raw runs are in
[benchmarks/v0.2.0-rc1-linux.jsonl](benchmarks/v0.2.0-rc1-linux.jsonl), and the git
history of this page has its write-up. In that run dartgo's first test run was 0.7x to
1.3x the speed of `flutter test`, and go_router's analysis and Gallery's tests were
handed off.

v0.1.0 was measured on Flutter 3.47.8 (Dart 3.13.7); its raw runs are in
[benchmarks/v0.1.0-linux.jsonl](benchmarks/v0.1.0-linux.jsonl). Two of its published
summaries were corrected after release: its warm `flutter analyze` runs were taken while
the analysis server's cache was still filling, and its test speed-up was the median of
all runs, mostly repeat runs. This page measures cold and warm analysis separately and
reports the first test run on its own.
