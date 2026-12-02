# Benchmarks

dartgo against the stock commands on nine public Flutter projects, on Flutter 3.50.1
(Dart 3.14.0). Every number here was measured; the raw runs are in
[benchmarks/v0.3.0-rc1-linux.jsonl](benchmarks/v0.3.0-rc1-linux.jsonl). They were taken
with the v0.3.0-rc1 build, commit `13ac9cb`; v0.3.0 has the same code.

In short:

- **Correctness:** in all 114 measured pairs dartgo exited with the same code as the stock
  command; analyzer diagnostics and normalized test results were identical. The one
  console difference is in Gallery's tests, which do not compile (see below).
- **Test:** dartgo is faster than `flutter test` on all eight projects with tests, on the
  first run in a fresh checkout (1.02x to 2.13x) and on repeat runs (1.08x to 4.41x;
  Gallery 19.6x).
- **Analyze:** faster than a cold `flutter analyze` (what CI sees) on seven of nine
  projects; slower than a warm one on most.
- **Format:** about 2x faster on code in the current style.

## Machine, build and method

- Ubuntu 24.04.4 LTS, Linux 6.8.0-117-generic x86_64, Boat VM (`default` size). CPU model: AMD EPYC. `nproc`: **4**. RAM: **8,130,932 KiB** (7.75 GiB). GNU `/usr/bin/time` was already installed. This is the same VM size as the v0.2.0 run, but the host was slower: the stock commands took about 1.5x longer than in that run. Compare speed-ups, not seconds, across the two runs.
- Flutter **3.50.1**, framework `ae9b586f34a8443573f82ef57c3bf914a908cbf7`, engine revision `4d35714800`; Dart **3.14.0** (linux_x64). Analytics disabled using `flutter config --no-analytics`.
- Built tree: `13ac9cb77ca7d3fe47200b1724131c02ad106053`. Go **1.27.4**, cross-compiled for linux/amd64. `dartgo version`: `dartgo v0.3.0-rc1 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)`. Binary SHA-256: `7b9822b000149e90320389e2e1ca8c09064ad04a2980975c2228180bfc10e548`.

```sh
git clone --depth 1 -b 3.50.1 https://github.com/flutter/flutter.git ~/flutter-3.50.1
export PATH="$HOME/bin:$HOME/flutter-3.50.1/bin:$PATH"
flutter --version
flutter config --no-analytics
dart --version
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w -X main.version=v0.3.0-rc1' -o ~/bin/dartgo ./cmd/dartgo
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

Project-start one-minute loads ranged 1.14–3.26 during the sweep. Alternating pairs reduce, but do not eliminate, host/cache noise. Small gaps inside the observed spread are inconclusive.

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
| provider | 0.210 [0.18–0.24] | 0.260 [0.21–0.30] | 0.81× | hand-off | 69.6 |
| flutter_hooks | 0.200 [0.17–0.21] | 0.250 [0.21–0.26] | 0.80× | hand-off | 71.2 |
| flutter_bloc | 0.150 [0.15–0.17] | 0.210 [0.18–0.25] | 0.71× | hand-off | 46.2 |
| go_router | 0.730 [0.68–0.77] | 0.340 [0.33–0.38] | 2.15× | native | 132.1 |
| wonderous | 0.570 [0.54–0.62] | 0.240 [0.22–0.27] | 2.38× | native | 91.9 |
| gallery | 3.420 [3.12–3.79] | 3.590 [3.39–3.96] | 0.95× | hand-off | 437.3 |
| lottie | 0.470 [0.45–0.51] | 0.230 [0.23–0.26] | 2.04× | native | 68.6 |
| flutter_svg | 0.160 [0.14–0.19] | 0.100 [0.08–0.11] | 1.60× | native | 40.5 |
| samples | 0.150 [0.11–0.18] | 0.080 [0.05–0.08] | 1.88× | native | 25.1 |

## Analyze (one cold stock, five warm-stock/dartgo pairs)

| Project | Cold Flutter seconds | Warm Flutter seconds | dartgo seconds | vs cold | vs warm | Path | dartgo peak MiB |
|---|---:|---:|---:|---:|---:|---|---:|
| provider | 14.600 [14.60–14.60] | 7.430 [6.46–11.73] | 7.470 [6.80–8.26] | 1.95× | 0.99× | native | 1936.8 |
| flutter_hooks | 12.290 [12.29–12.29] | 5.040 [2.01–6.73] | 7.280 [6.75–7.47] | 1.69× | 0.69× | native | 2123.0 |
| flutter_bloc | 6.670 [6.67–6.67] | 5.980 [4.55–6.11] | 7.980 [7.66–8.61] | 0.84× | 0.75× | native | 1918.2 |
| go_router | 13.760 [13.76–13.76] | 1.750 [1.70–1.78] | 8.180 [7.94–8.57] | 1.68× | 0.21× | native | 2178.9 |
| wonderous | 14.810 [14.81–14.81] | 3.630 [1.97–8.02] | 9.040 [8.93–9.88] | 1.64× | 0.40× | native | 3225.1 |
| gallery | 22.610 [22.61–22.61] | 2.080 [1.93–5.70] | 27.090 [25.37–28.91] | 0.83× | 0.08× | native | 4295.9 |
| lottie | 15.910 [15.91–15.91] | 4.270 [2.11–4.83] | 8.380 [8.03–8.90] | 1.90× | 0.51× | native | 2551.3 |
| flutter_svg | 8.340 [8.34–8.34] | 6.880 [5.03–7.21] | 4.590 [4.38–5.20] | 1.82× | 1.50× | native | 1337.7 |
| samples | 11.680 [11.68–11.68] | 10.470 [9.94–11.15] | 6.720 [6.24–6.97] | 1.74× | 1.56× | native | 2185.5 |

go_router is now analyzed natively: v0.2.0 handed it off because of its `fix_data.yaml`.
Cold Flutter is one run per project. After the sweep, Gallery got four more cold stock
runs, each right after deleting `~/.dartServer` (run labels `cold-extra-1` to
`cold-extra-4`): 21.67, 21.91, 22.40, 22.61 and 22.69 seconds, median **22.40**, which
the README uses. Against it dartgo is 0.83×.

## Test (run 1 and runs 2–3 separately)

| Project | Stock run 1 seconds | dartgo run 1 seconds | Speed-up run 1 | Stock runs 2–3 seconds | dartgo runs 2–3 seconds | Speed-up warm | Path | dartgo peak MiB, run 1 / warm |
|---|---:|---:|---:|---:|---:|---:|---|---:|
| provider | 27.970 | 18.440 | 1.52× | 15.550 [14.85–16.25] | 4.790 [4.76–4.82] | 3.25× | native | 1011.1 / 460.1 |
| flutter_hooks | 40.460 | 18.970 | 2.13× | 26.445 [26.22–26.67] | 5.990 [5.95–6.03] | 4.41× | native | 1019.3 / 319.9 |
| flutter_bloc | 17.390 | 11.580 | 1.50× | 9.905 [9.86–9.95] | 3.515 [3.51–3.52] | 2.82× | native | 675.5 / 273.0 |
| go_router | 56.030 | 34.010 | 1.65× | 42.825 [42.68–42.97] | 22.065 [21.96–22.17] | 1.94× | native | 1023.7 / 439.7 |
| wonderous | not run | not run | — | not run | not run | — | not run | — / — |
| gallery | 37.610 | 31.800 | 1.18× | 23.465 [23.21–23.72] | 1.200 [1.12–1.28] | 19.55× | native | 729.3 / 189.8 |
| lottie | 78.680 | 77.170 | 1.02× | 65.155 [64.61–65.70] | 60.600 [60.40–60.80] | 1.08× | native | 1101.3 / 528.2 |
| flutter_svg | 19.690 | 16.940 | 1.16× | 12.605 [12.48–12.73] | 8.770 [8.71–8.83] | 1.44× | native | 647.1 / 491.9 |
| samples | 16.460 | 16.010 | 1.03× | 5.230 [5.10–5.36] | 2.775 [2.75–2.80] | 1.88× | native | 987.2 / 331.2 |

Wonderous has no `test/*_test.dart`; the harness skips its tests. Gallery's tests now run
natively; v0.2.0 handed them off. Its warm runs are fast because dartgo caches which
files fail to compile until a source changes, and the passing files' programs are cached
too. Lottie runs every file in its own tester process because the files load fonts, so it
gains the least.

## Correctness: every measured pair

Format and analyze output was compared line by line on stdout and stderr, after removing
only the elapsed-time text and dartgo's hand-off lines. Analyzer diagnostic lines were
compared exactly, including order and locations. Each stock/dartgo JSON reporter pair was
normalized with `dartgo test-normalize` and compared. Test console lines other than
progress lines were also compared as multisets (order ignored). All comparisons include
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
differences and no normalized test-result differences were found.**

**One console difference: Gallery's tests.** Five of Gallery's seven test files do not
compile on Flutter 3.50.1. Both tools print the same compile errors in the `Failed to load`
lines on stdout, report the same results and exit 1. Stock `flutter test` also copies the
compiler's output to stderr (5,892 lines per run) and, after each broken file, prints
`Error: The Dart compiler exited unexpectedly.` and a 13-line `flutter_tools` stack trace.
dartgo prints neither. [test.md](test.md) lists this as a known difference.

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

Raw measurements: [v0.3.0-rc1-linux.jsonl](benchmarks/v0.3.0-rc1-linux.jsonl). Each record contains project, tool, command, run, elapsed seconds, peak MiB and exit. Default sweep: 237 records (9 × 21 format/analyze records plus 8 × 6 test records); four supplemental Gallery cold-analyze records make 241. Raw output streams, reporter JSON and diffs are not part of this repository.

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
