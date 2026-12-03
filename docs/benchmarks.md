# Benchmarks

dartgo against the stock commands on nine public Flutter projects, on Flutter 3.50.1
(Dart 3.14.0). Every number here was measured; the raw runs are in
[benchmarks/v0.4.0-linux.jsonl](benchmarks/v0.4.0-linux.jsonl). They were taken
with the published v0.4.0 release binary, which was downloaded, not built.

In short:

- **Correctness:** in all 114 measured pairs dartgo exited with the same code as the stock
  command; analyzer output and normalized test results were identical.
- **Test:** dartgo is faster than `flutter test` on six of the eight projects with tests
  on the first run in a fresh checkout (1.10x to 2.06x). On lottie (0.92x) and samples
  (0.97x) the first run was slower; v0.4.0 made no test changes, and each is a single
  sample per tool, so read both as noise. On repeat runs it is faster on all eight
  (1.16x to 4.58x; Gallery 22.8x).
- **Analyze:** faster than a cold `flutter analyze` (what CI sees) on all nine projects
  (1.72x to 3.49x); slower than a warm one on go_router, wonderous, Gallery and lottie.
- **Format:** 2.5x to 5.0x faster on code in the current style.

## Machine, build and method

- Ubuntu 24.04.4 LTS, Linux 6.8.0-117-generic x86_64, Boat VM (`default` size). CPU model: AMD EPYC. `nproc`: **4**. RAM: **8,130,932 KiB** (7.75 GiB). This is the same VM size as the v0.3.0 run, but the host was faster: the stock commands took about 0.6 to 0.7 of their v0.3.0 time. Compare speed-ups, not seconds, across the two runs.
- Flutter **3.50.1**, framework `ae9b586f34a8443573f82ef57c3bf914a908cbf7`, engine revision `4d35714800`; Dart **3.14.0** (linux_x64). Analytics disabled using `flutter config --no-analytics`.
- Binary: the `dartgo` binary from the v0.4.0 release archive `dartgo-linux-amd64.tar.gz`, downloaded from the GitHub release. `dartgo version`: `dartgo v0.4.0 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)`. Binary SHA-256: `401e5142e48f7b474e7081d234928f88b03de670367b73c2d95fd230eae556a5`.

```sh
git clone --depth 1 -b 3.50.1 https://github.com/flutter/flutter.git ~/flutter-3.50.1
export PATH="$HOME/bin:$HOME/flutter-3.50.1/bin:$PATH"
flutter --version
flutter config --no-analytics
dart --version
mkdir -p ~/bin
curl -fsSL https://github.com/codenameakshay/dartgo/releases/download/v0.4.0/dartgo-linux-amd64.tar.gz \
  | tar -xz -C ~/bin --strip-components=1 dartgo-linux-amd64/dartgo
sha256sum ~/bin/dartgo
dartgo version
export DARTGO_SDK="$HOME/flutter-3.50.1/bin/cache/dart-sdk"
export CI=true FLUTTER_SUPPRESS_ANALYTICS=true
# For each checkout, sequentially:
rm -rf ~/.cache/dartgo   # no dartgo cache from an earlier project
flutter pub get
RESULTS="$HOME/work/results.jsonl" bash tool/bench-public.sh <label> <package-dir>
```

The harness is unchanged from the v0.3.0 run. Defaults: one unrecorded format warm-up per tool, then five alternating format pairs; one stock analyze after deleting `~/.dartServer`, three unmeasured stock warm-ups, then five alternating warm-stock/dartgo analyze pairs; three alternating test pairs at `-j 2`, with a JSON file reporter. Each timed command has a 600-second timeout. No timeout occurred. Projects and commands never ran concurrently.

dartgo keeps a global cache in `~/.cache/dartgo` (the compiled test harness and shaders) that every project shares. It was deleted before each project, so each project's first test run starts without it, as on a fresh CI runner. Its per-project cache in `.dart_tool` starts empty because each checkout is fresh.

“Cold” means only the analyzer server cache was removed, not OS/page/pub caches. Test run 1 includes compilation, but stock always runs first and can warm shared artifacts for dartgo. Test runs 2–3 reuse each tool's own caches. Warm test medians have only two samples. Rows below show median seconds **[min–max]**; cold/run-1 rows are single samples. Speed-up = stock / dartgo, so below 1× means dartgo is slower. RSS is the **maximum observed peak MiB** of dartgo across the indicated measured runs, including child processes/delegation as captured by GNU time, not Go heap size.

Project-start one-minute loads ranged 0.98–3.04 during the sweep. Alternating pairs reduce, but do not eliminate, host/cache noise. Small gaps inside the observed spread are inconclusive.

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

## Format (five measured pairs)

| Project | Stock dart seconds | dartgo seconds | Speed-up | Path | dartgo peak MiB |
|---|---:|---:|---:|---|---:|
| provider | 0.130 [0.09–0.16] | 0.140 [0.11–0.15] | 0.93× | hand-off | 69.5 |
| flutter_hooks | 0.080 [0.08–0.09] | 0.080 [0.08–0.09] | 1.00× | hand-off | 70.9 |
| flutter_bloc | 0.050 [0.05–0.05] | 0.060 [0.05–0.07] | 0.83× | hand-off | 46.1 |
| go_router | 0.430 [0.41–0.46] | 0.160 [0.16–0.19] | 2.69× | native | 124.1 |
| wonderous | 0.300 [0.29–0.32] | 0.110 [0.10–0.12] | 2.73× | native | 98.5 |
| gallery | 2.380 [2.02–2.63] | 2.270 [2.22–2.49] | 1.05× | hand-off | 441.6 |
| lottie | 0.300 [0.30–0.35] | 0.120 [0.11–0.14] | 2.50× | native | 69.9 |
| flutter_svg | 0.090 [0.08–0.09] | 0.020 [0.02–0.03] | 4.50× | native | 39.8 |
| samples | 0.050 [0.05–0.05] | 0.010 [0.01–0.01] | 5.00× | native | 24.6 |

The four hand-off rows (provider, flutter_hooks, flutter_bloc, gallery) time `dart format` run by dartgo, so they show no speed-up. Their gaps are inside the noise.

## Analyze (one cold stock, five warm-stock/dartgo pairs)

| Project | Cold Flutter seconds | Warm Flutter seconds | dartgo seconds | vs cold | vs warm | Path | dartgo peak MiB |
|---|---:|---:|---:|---:|---:|---|---:|
| provider | 9.130 [9.13–9.13] | 5.750 [5.71–6.64] | 3.110 [2.74–3.66] | 2.94× | 1.85× | native | 2200.2 |
| flutter_hooks | 7.700 [7.70–7.70] | 3.670 [1.27–4.38] | 2.700 [2.55–2.72] | 2.85× | 1.36× | native | 2271.0 |
| flutter_bloc | 4.910 [4.91–4.91] | 4.180 [3.58–4.48] | 1.540 [1.41–1.78] | 3.19× | 2.71× | native | 1575.8 |
| go_router | 8.470 [8.47–8.47] | 0.960 [0.91–1.40] | 3.390 [2.87–3.43] | 2.50× | 0.28× | native | 2984.2 |
| wonderous | 10.580 [10.58–10.58] | 2.460 [2.31–7.09] | 3.680 [3.50–4.04] | 2.88× | 0.67× | native | 3619.4 |
| gallery | 14.680 [14.68–14.68] | 1.220 [1.13–1.35] | 8.530 [7.15–9.37] | 1.72× | 0.14× | native | 3857.8 |
| lottie | 13.030 [13.03–13.03] | 3.070 [1.18–5.39] | 3.900 [3.64–4.67] | 3.34× | 0.79× | native | 3799.9 |
| flutter_svg | 6.140 [6.14–6.14] | 4.830 [3.46–5.72] | 1.970 [1.95–2.02] | 3.12× | 2.45× | native | 1780.3 |
| samples | 8.750 [8.75–8.75] | 7.740 [6.80–8.62] | 2.510 [2.31–2.83] | 3.49× | 3.08× | native | 2194.9 |

Cold Flutter is one run per project. This run has no extra cold runs for Gallery.

## Test (run 1 and runs 2–3 separately)

| Project | Stock run 1 seconds | dartgo run 1 seconds | Speed-up run 1 | Stock runs 2–3 seconds | dartgo runs 2–3 seconds | Speed-up warm | Path | dartgo peak MiB, run 1 / warm |
|---|---:|---:|---:|---:|---:|---:|---|---:|
| provider | 19.100 | 13.200 | 1.45× | 9.965 [9.94–9.99] | 3.180 [3.13–3.23] | 3.13× | native | 1023.9 / 458.7 |
| flutter_hooks | 24.250 | 11.750 | 2.06× | 15.780 [14.93–16.63] | 3.445 [3.23–3.66] | 4.58× | native | 967.2 / 338.4 |
| flutter_bloc | 11.230 | 8.540 | 1.31× | 6.220 [6.01–6.43] | 2.205 [2.19–2.22] | 2.82× | native | 641.4 / 269.3 |
| go_router | 41.260 | 21.740 | 1.90× | 26.130 [25.02–27.24] | 14.250 [12.83–15.67] | 1.83× | native | 1023.4 / 441.4 |
| wonderous | not run | not run | — | not run | not run | — | not run | — / — |
| gallery | 26.600 | 24.210 | 1.10× | 15.930 [15.92–15.94] | 0.700 [0.68–0.72] | 22.76× | native | 781.7 / 188.8 |
| lottie | 52.950 | 57.630 | 0.92× | 46.380 [42.47–50.29] | 40.105 [39.76–40.45] | 1.16× | native | 1065.9 / 535.3 |
| flutter_svg | 15.480 | 11.770 | 1.32× | 7.690 [7.64–7.74] | 5.735 [5.70–5.77] | 1.34× | native | 651.4 / 502.8 |
| samples | 12.180 | 12.530 | 0.97× | 3.800 [3.80–3.80] | 1.865 [1.74–1.99] | 2.04× | native | 981.2 / 331.0 |

Wonderous has no `test/*_test.dart`; the harness skips its tests. Lottie (0.92×) and
samples (0.97×) were slower than stock on run 1. v0.4.0 made no change to the test
command, and run 1 is one sample per tool, so these gaps are noise. Their repeat runs were
faster (1.16× and 2.04×). Gallery's warm runs are fast because dartgo caches which
files fail to compile until a source changes, and the passing files' programs are cached
too. Lottie runs every file in its own tester process because the files load fonts, so it
gains the least.

## Correctness: every measured pair

Format and analyze output was compared line by line on stdout and stderr, after removing
only the elapsed-time text (and, for format, dartgo's hand-off line). Each stock/dartgo
JSON reporter pair was normalized with `dartgo test-normalize` and compared. All
comparisons include failing exits. Test stderr was byte-identical on all 24 test pairs.
The counts are the same as in the v0.3.0 run: diagnostic lines 7 (provider), 10
(flutter_bloc), 35 (wonderous) and 687 (gallery), and none elsewhere; normalized test
records per run 280 (provider), 224 (flutter_hooks), 94 (flutter_bloc), 482 (go_router),
7 (gallery), 1,617 (lottie), 95 (flutter_svg) and 9 (samples).

| Project | Format exits stock/dartgo (all 5) | Analyze exits stock/dartgo (all 5; cold same) | Analyze output | Test exits stock/dartgo (all 3) | Normalized test results |
|---|---|---|---|---|---|
| provider | 0/0 | 1/1 | identical | 0/0 | identical (3 of 3) |
| flutter_hooks | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |
| flutter_bloc | 0/0 | 1/1 | identical | 0/0 | identical (3 of 3) |
| go_router | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |
| wonderous | 1/1 | 1/1 | identical | not run | not run |
| gallery | 0/0 | 1/1 | identical | 1/1 | identical (3 of 3) |
| lottie | 0/0 | 0/0 | identical | 1/1 | identical (3 of 3) |
| flutter_svg | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |
| samples | 0/0 | 0/0 | identical | 0/0 | identical (3 of 3) |

**All 114 measured pairs (45 format, 45 analyze, 24 test) matched: no exit-code
differences, no different analyzer output, no format output differences and no
normalized test-result differences were found.**

Inherited failures: provider, flutter_bloc, Wonderous and Gallery have analyzer
diagnostics and exit 1. Wonderous format exits 1 on both tools (format changes needed).
Gallery's and Lottie's tests exit 1 on both tools. Several of Gallery's test files do not
compile on Flutter 3.50.1, and Lottie has golden-image mismatches; both tools report the
same results. No failing suite was patched or rerun to replace unfavorable measurements.

### Every hand-off line (verbatim; identical repetitions grouped)

Only the format command handed off, on code in the pre-3.7 short style. Each line below
appeared in all six format runs of its project (the warm-up and the five measured).

```text
provider:      dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 2.12, below 3.7), which is not ported
flutter_hooks: dartgo: handing off to dart format: example/lib/custom_hook_function.dart uses the short style (language version 3.6, below 3.7), which is not ported
flutter_bloc:  dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 3.0, below 3.7), which is not ported
gallery:       dartgo: handing off to dart format: lib/codeviewer/code_displayer.dart uses the short style (language version 3.1, below 3.7), which is not ported
```

## Artifacts and limitations

Raw measurements: [v0.4.0-linux.jsonl](benchmarks/v0.4.0-linux.jsonl). Each record contains project, tool, command, run, elapsed seconds, peak MiB and exit. Default sweep: 237 records (9 × 21 format/analyze records plus 8 × 6 test records); there are no supplemental records. Raw output streams, reporter JSON and diffs are not part of this repository.

Timing distributions include shared-host noise and asymmetrical test caches. This run and the v0.3.0 run were on different hosts of the same size, so they are not a before/after comparison of dartgo builds.

## Reproduce

```sh
git clone --depth 1 https://github.com/rrousselGit/provider
(cd provider/packages/provider && flutter pub get)
RESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider
```

The script needs GNU time, so it runs on Linux. It deletes `~/.dartServer` to time the cold
`flutter analyze`, then runs 3 unmeasured analyzes to warm the cache before the warm runs.
Delete `~/.cache/dartgo` before it to time a first test run without dartgo's global cache.

## Earlier results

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
