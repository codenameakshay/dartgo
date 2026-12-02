# Benchmarks

dartgo against the stock commands on nine public Flutter projects, on Flutter 3.50.1
(Dart 3.14.0). Every number here was measured; the raw runs are in
[benchmarks/v0.3.0-linux.jsonl](benchmarks/v0.3.0-linux.jsonl). They were taken
with the v0.3.0-rc2 build, commit `04e89c8`; v0.3.0 has the same code.

In short:

- **Correctness:** in all 114 measured pairs dartgo exited with the same code as the stock
  command; analyzer diagnostics, normalized test results and test stderr were identical.
- **Test:** dartgo is faster than `flutter test` on all eight projects with tests, on the
  first run in a fresh checkout (1.01x to 2.02x) and on repeat runs (1.09x to 4.82x;
  Gallery 20.9x).
- **Analyze:** faster than a cold `flutter analyze` (what CI sees) on seven of nine
  projects; slower than a warm one on most.
- **Format:** about 2x faster on code in the current style.

## Machine, build and method

- Ubuntu 24.04.4 LTS, Linux 6.8.0-117-generic x86_64, Boat VM (`default` size). CPU model: AMD EPYC. `nproc`: **4**. RAM: **8,130,932 KiB** (7.75 GiB). GNU `/usr/bin/time` was already installed. This is the same VM size as the v0.2.0 run, but the host was slower: the stock commands took about 1.5x longer than in that run. Compare speed-ups, not seconds, across the two runs.
- Flutter **3.50.1**, framework `ae9b586f34a8443573f82ef57c3bf914a908cbf7`, engine revision `4d35714800`; Dart **3.14.0** (linux_x64). Analytics disabled using `flutter config --no-analytics`.
- Built tree: `04e89c8aa24dc91b6b10c175145f412ee96905fa`. Go **1.27.4**, cross-compiled for linux/amd64. `dartgo version`: `dartgo v0.3.0-rc2 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)`. Binary SHA-256: `8a439a059c854380e4c4ffcc4af64426bf80a06351b49f54c5fcc5aef48156c9`.

```sh
git clone --depth 1 -b 3.50.1 https://github.com/flutter/flutter.git ~/flutter-3.50.1
export PATH="$HOME/bin:$HOME/flutter-3.50.1/bin:$PATH"
flutter --version
flutter config --no-analytics
dart --version
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w -X main.version=v0.3.0-rc2' -o ~/bin/dartgo ./cmd/dartgo
dartgo version
export DARTGO_SDK="$HOME/flutter-3.50.1/bin/cache/dart-sdk"
export CI=true FLUTTER_SUPPRESS_ANALYTICS=true
# For each checkout, sequentially:
rm -rf ~/.cache/dartgo   # no dartgo cache from an earlier project
flutter pub get
RESULTS="$HOME/work/results.jsonl" bash tool/bench-public.sh <label> <package-dir>
```

The harness is unchanged from the v0.2.0 run. Defaults: one unrecorded format warm-up per tool, then five alternating format pairs; one stock analyze after deleting `~/.dartServer`, three unmeasured stock warm-ups, then five alternating warm-stock/dartgo analyze pairs; three alternating test pairs at `-j 2`, with a JSON file reporter. Each timed command has a 600-second timeout. No timeout occurred. Projects and commands never ran concurrently.

dartgo keeps a global cache in `~/.cache/dartgo` (the compiled test harness and shaders) that every project shares. It was deleted before each project, so each project's first test run starts without it, as on a fresh CI runner. Its per-project cache in `.dart_tool` starts empty because each checkout is fresh.

“Cold” means only the analyzer server cache was removed, not OS/page/pub caches. Test run 1 includes compilation, but stock always runs first and can warm shared artifacts for dartgo. Test runs 2–3 reuse each tool's own caches. Warm test medians have only two samples. Rows below show median seconds **[min–max]**; cold/run-1 rows are single samples. Speed-up = stock / dartgo, so below 1× means dartgo is slower. RSS is the **maximum observed peak MiB** of dartgo across the indicated measured runs, including child processes/delegation as captured by GNU time, not Go heap size.

Project-start one-minute loads ranged 0.57–3.00 during the sweep. Alternating pairs reduce, but do not eliminate, host/cache noise. Small gaps inside the observed spread are inconclusive.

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
| provider | 0.210 [0.19–0.24] | 0.280 [0.27–0.29] | 0.75× | hand-off | 69.1 |
| flutter_hooks | 0.200 [0.17–0.23] | 0.260 [0.23–0.28] | 0.77× | hand-off | 70.6 |
| flutter_bloc | 0.130 [0.13–0.14] | 0.200 [0.17–0.21] | 0.65× | hand-off | 46.2 |
| go_router | 0.720 [0.71–0.82] | 0.330 [0.32–0.34] | 2.18× | native | 131.5 |
| wonderous | 0.570 [0.55–0.59] | 0.250 [0.23–0.27] | 2.28× | native | 97.5 |
| gallery | 3.430 [3.29–3.51] | 3.280 [3.19–3.64] | 1.05× | hand-off | 435.7 |
| lottie | 0.500 [0.47–0.51] | 0.240 [0.22–0.26] | 2.08× | native | 71.8 |
| flutter_svg | 0.160 [0.15–0.18] | 0.090 [0.07–0.11] | 1.78× | native | 40.6 |
| samples | 0.120 [0.11–0.14] | 0.050 [0.05–0.06] | 2.40× | native | 25.2 |

## Analyze (one cold stock, five warm-stock/dartgo pairs)

| Project | Cold Flutter seconds | Warm Flutter seconds | dartgo seconds | vs cold | vs warm | Path | dartgo peak MiB |
|---|---:|---:|---:|---:|---:|---|---:|
| provider | 15.710 [15.71–15.71] | 7.280 [6.47–9.36] | 7.130 [6.64–7.75] | 2.20× | 1.02× | native | 2003.7 |
| flutter_hooks | 12.170 [12.17–12.17] | 5.230 [2.03–6.58] | 6.810 [6.70–6.96] | 1.79× | 0.77× | native | 2155.1 |
| flutter_bloc | 7.160 [7.16–7.16] | 5.830 [4.03–6.82] | 7.880 [7.68–8.19] | 0.91× | 0.74× | native | 1898.5 |
| go_router | 13.220 [13.22–13.22] | 1.650 [1.61–2.06] | 7.800 [7.58–8.00] | 1.69× | 0.21× | native | 2193.5 |
| wonderous | 15.070 [15.07–15.07] | 3.360 [1.89–6.02] | 8.960 [8.41–9.68] | 1.68× | 0.37× | native | 3226.2 |
| gallery | 23.030 [23.03–23.03] | 2.070 [2.02–2.12] | 26.650 [25.47–27.13] | 0.86× | 0.08× | native | 4217.7 |
| lottie | 16.630 [16.63–16.63] | 4.190 [2.01–6.12] | 9.010 [8.90–11.42] | 1.85× | 0.47× | native | 2498.4 |
| flutter_svg | 8.190 [8.19–8.19] | 6.410 [5.17–7.42] | 4.570 [4.51–4.74] | 1.79× | 1.40× | native | 1348.8 |
| samples | 11.540 [11.54–11.54] | 10.490 [9.89–10.95] | 6.830 [6.56–7.48] | 1.69× | 1.54× | native | 2159.5 |

go_router is now analyzed natively: v0.2.0 handed it off because of its `fix_data.yaml`.
Cold Flutter is one run per project. After the sweep, Gallery got four more cold stock
runs, each right after deleting `~/.dartServer` (run labels `cold-extra-1` to
`cold-extra-4`): 22.05, 22.61, 23.03, 23.22 and 23.50 seconds, median **23.03**, which
the README uses. Against it dartgo is 0.86×.

## Test (run 1 and runs 2–3 separately)

| Project | Stock run 1 seconds | dartgo run 1 seconds | Speed-up run 1 | Stock runs 2–3 seconds | dartgo runs 2–3 seconds | Speed-up warm | Path | dartgo peak MiB, run 1 / warm |
|---|---:|---:|---:|---:|---:|---:|---|---:|
| provider | 26.190 | 17.510 | 1.50× | 14.480 [14.42–14.54] | 4.390 [4.33–4.45] | 3.30× | native | 1000.5 / 458.1 |
| flutter_hooks | 39.860 | 19.770 | 2.02× | 27.715 [26.77–28.66] | 5.750 [5.65–5.85] | 4.82× | native | 937.4 / 337.0 |
| flutter_bloc | 17.020 | 12.190 | 1.40× | 10.610 [10.30–10.92] | 3.695 [3.56–3.83] | 2.87× | native | 621.8 / 280.4 |
| go_router | 55.770 | 35.020 | 1.59× | 42.920 [42.83–43.01] | 20.660 [20.23–21.09] | 2.08× | native | 1073.3 / 449.1 |
| wonderous | not run | not run | — | not run | not run | — | not run | — / — |
| gallery | 39.710 | 33.610 | 1.18× | 23.425 [23.06–23.79] | 1.120 [1.11–1.13] | 20.92× | native | 732.5 / 188.3 |
| lottie | 80.930 | 79.890 | 1.01× | 67.685 [66.58–68.79] | 62.135 [61.58–62.69] | 1.09× | native | 947.9 / 520.2 |
| flutter_svg | 20.880 | 18.450 | 1.13× | 12.915 [12.78–13.05] | 8.740 [8.65–8.83] | 1.48× | native | 690.0 / 497.4 |
| samples | 17.490 | 16.590 | 1.05× | 5.620 [5.53–5.71] | 2.855 [2.81–2.90] | 1.97× | native | 956.7 / 329.7 |

Wonderous has no `test/*_test.dart`; the harness skips its tests. Gallery's tests now run
natively; v0.2.0 handed them off. Its warm runs are fast because dartgo caches which
files fail to compile until a source changes, and the passing files' programs are cached
too. Lottie runs every file in its own tester process because the files load fonts, so it
gains the least.

## Correctness: every measured pair

Format and analyze output was compared line by line on stdout and stderr, after removing
only the elapsed-time text and dartgo's hand-off lines. Analyzer diagnostic lines were
compared exactly, including order and locations. Each stock/dartgo JSON reporter pair was
normalized with `dartgo test-normalize` and compared. Test stderr was compared byte for
byte, and test stdout lines other than progress lines as multisets (order ignored). All comparisons include
failing exits.

| Project | Format exits stock/dartgo (all 5) | Analyze exits stock/dartgo (all 5; cold same) | Diagnostic lines stock/dartgo | Test exits stock/dartgo (all 3) | Normalized records stock/dartgo per run |
|---|---|---|---|---|---|
| provider | 0/0 | 1/1 | 7/7 | 0/0 | 280/280, 280/280, 280/280 |
| flutter_hooks | 0/0 | 0/0 | 0/0 | 0/0 | 224/224, 224/224, 224/224 |
| flutter_bloc | 0/0 | 1/1 | 10/10 | 0/0 | 94/94, 94/94, 94/94 |
| go_router | 0/0 | 0/0 | 0/0 | 0/0 | 482/482, 482/482, 482/482 |
| wonderous | 1/1 | 1/1 | 35/35 | not run | not run |
| gallery | 0/0 | 1/1 | 687/687 | 1/1 | 7/7, 7/7, 7/7 |
| lottie | 0/0 | 0/0 | 0/0 | 1/1 | 1617/1617, 1617/1617, 1617/1617 |
| flutter_svg | 0/0 | 0/0 | 0/0 | 0/0 | 95/95, 95/95, 95/95 |
| samples | 0/0 | 0/0 | 0/0 | 0/0 | 9/9, 9/9, 9/9 |

**No exit-code differences, no different analyzer diagnostic lines, no format output
differences, no test stderr differences and no normalized test-result differences were
found.**

**Gallery's compile failures.** Five of Gallery's seven test files do not compile on
Flutter 3.50.1. Both tools print the same `Failed to load` errors, report the same results
and exit 1. Both also copy the compiler's output to stderr (5,892 lines per run, identical
bytes) and, after each broken file, report `Error: The Dart compiler exited unexpectedly.`
with the same `flutter_tools` stack trace on the first file's load test.

Inherited failures: provider (7), flutter_bloc (10), Wonderous (35) and Gallery (687) have
analyzer diagnostics and exit 1. Wonderous format exits 1 on both tools (format changes
needed). Gallery tests produce 2 successes and 5 errors per run: unresolved
`package:flutter_gen/gen_l10n/...` imports and google_fonts constant-evaluation errors.
Lottie produces 1,583 successes and 34 errors per run from golden-image mismatches. No
failing suite was patched or rerun to replace unfavorable measurements.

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

Raw measurements: [v0.3.0-linux.jsonl](benchmarks/v0.3.0-linux.jsonl). Each record contains project, tool, command, run, elapsed seconds, peak MiB and exit. Default sweep: 237 records (9 × 21 format/analyze records plus 8 × 6 test records); four supplemental Gallery cold-analyze records make 241. Raw output streams, reporter JSON and diffs are not part of this repository.

Timing distributions include shared-host noise and asymmetrical test caches. This run and the v0.2.0 run were on different hosts of the same size, so they are not a before/after comparison of dartgo builds.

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
