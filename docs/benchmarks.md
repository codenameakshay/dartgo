# Benchmarks

dartgo against the stock commands on nine public Flutter projects, on Flutter 3.50.1
(Dart 3.14.0). Every number here was measured; the raw runs are in
[benchmarks/v0.5.0-linux.jsonl](benchmarks/v0.5.0-linux.jsonl). They were taken with
dartgo v0.5.0 built from commit `1d78b06bc`, which has the same Go code as the release.

This run used a 4-core Linux **arm64** host, not the x86-64 VM of the v0.4.0 run. Most
stock commands took 1.5x to 2.5x as long here as on that VM (a first `flutter test` 1.0x
to 2.0x), and a warm `flutter analyze` took 0.3x to 2.3x as long. Compare speed-ups, not
seconds, across the two runs.

In short:

- **Correctness:** in all 222 measured pairs dartgo exited with the same code as the
  stock command, and analyzer output was identical, with and without dartgo's caches.
  Normalized test results were identical on seven of the eight projects with tests. On
  gallery, stock reported one more record in all three runs, a timing-dependent error
  on the loading test of its first file (see Test); dartgo v0.4.2 behaves the same.
- **Test:** on the first run in a fresh checkout dartgo is faster than `flutter test` on
  six of the eight projects with tests (1.07x to 1.98x); samples (0.99x) is even and
  gallery (0.86x) is slower. On repeat runs it is faster on all eight (1.06x to 4.10x).
- **Analyze:** with its cache off, as in a CI job without a restored cache, dartgo is
  2.60x to 4.29x faster than a cold `flutter analyze` on all nine projects, and slower
  than a warm one (0.25x to 0.75x). With its cache, an unchanged project's run takes
  10 ms or less and about 20 MiB, against 1.65 to 2.63 s for a warm `flutter analyze`.
- **Format:** with its cache off, 3.4x to 4.7x faster on code in the current style
  (samples: 0.10 s against 0.01 s).
  With its cache, an unchanged project takes 10 ms or less. Code in the pre-3.7 short
  style is handed to `dart format`, which the cache does not change.

## Machine, build and method

- Ubuntu 24.04.5 LTS, Linux 7.0.0-1017-oracle aarch64, Oracle Cloud VM. CPU: Neoverse-N1. `nproc`: **4**. RAM: **24,548,032 KiB** (23.4 GiB). The host is shared: before each project the run waited until the one-minute load was 1.5 or less (waits of 2 to 8 minutes).
- Flutter **3.50.1**, framework `ae9b586f34a8443573f82ef57c3bf914a908cbf7`, engine revision `4d35714800`; Dart **3.14.0** (linux_arm64). Analytics disabled using `flutter config --no-analytics`.
- Binary: built with `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -X main.version=v0.5.0' ./cmd/dartgo` (go1.27.5 linux/arm64) at commit `1d78b06bc`. `dartgo version`: `dartgo v0.5.0 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)`. Binary SHA-256: `230f464a21516dc852bae935d896c71a3f5383b184af1bb04b05d18d996f932c`.

```sh
git clone --depth 1 -b 3.50.1 https://github.com/flutter/flutter.git ~/flutter-3.50.1
export PATH="$HOME/bin:$HOME/flutter-3.50.1/bin:$PATH"
flutter config --no-analytics
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w -X main.version=v0.5.0' -o ~/bin/dartgo ./cmd/dartgo
export DARTGO_SDK="$HOME/flutter-3.50.1/bin/cache/dart-sdk"
export CI=true FLUTTER_SUPPRESS_ANALYTICS=true
# For each checkout, sequentially:
rm -rf ~/.cache/dartgo   # no dartgo cache from an earlier project
flutter pub get
RESULTS="$HOME/work/results.jsonl" bash tool/bench-public.sh <label> <package-dir>
```

dartgo v0.5.0 keeps caches for format and analyze, so the harness now times dartgo two
ways. The paired runs set `DARTGO_NO_CACHE=1`, which is what a CI job sees without a
restored cache, and compare with the v0.4.0 run. Then one `fill` run writes the cache,
and five `cached` runs time unchanged repeats. The harness sets `DARTGO_NO_DAEMON=1`, so
no resident analyze worker outlives a run. Otherwise it is unchanged: one unrecorded
format warm-up per tool, then five alternating format pairs; one stock analyze after
deleting `~/.dartServer`, three unmeasured stock warm-ups, then five alternating
warm-stock/dartgo analyze pairs; three alternating test pairs at `-j 2`, with a JSON
file reporter. Each timed command has a 600-second timeout. No timeout occurred.
Projects and commands never ran concurrently.

`~/.cache/dartgo` was deleted before each project, so each project's first test run
starts without dartgo's global cache, as on a fresh CI runner.

“Cold” means only the analyzer server cache was removed, not OS/page/pub caches. Test run 1 includes compilation, but stock always runs first and can warm shared artifacts for dartgo. Test runs 2–3 reuse each tool's own caches. Warm test medians have only two samples. Rows below show median seconds **[min–max]**; cold/run-1/fill rows are single samples. Speed-up = stock / dartgo, so below 1× means dartgo is slower. GNU time reports whole hundredths of a second, so cached times of 0.00 to 0.01 s mean 10 ms or less, and cached speed-ups are lower bounds computed with 0.01 s. RSS is the **maximum observed peak MiB** of dartgo across the indicated measured runs, including child processes/delegation as captured by GNU time, not Go heap size.

Project-start one-minute loads ranged 0.47–1.50 during the sweep. Alternating pairs reduce, but do not eliminate, host/cache noise. Small gaps inside the observed spread are inconclusive.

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

## Format (five measured pairs, then five cached runs)

| Project | Stock dart seconds | dartgo seconds, no cache | Speed-up | dartgo seconds, cached | Speed-up, cached | Path | dartgo peak MiB, no cache / cached |
|---|---:|---:|---:|---:|---:|---|---:|
| provider | 0.210 [0.20–0.21] | 0.210 [0.21–0.22] | 1.00× | 0.210 [0.21–0.22] | — | hand-off | 68.2 / 68.2 |
| flutter_hooks | 0.200 [0.19–0.20] | 0.210 [0.20–0.21] | 0.95× | 0.210 [0.20–0.21] | — | hand-off | 70.3 / 69.9 |
| flutter_bloc | 0.120 [0.11–0.13] | 0.130 [0.12–0.16] | 0.92× | 0.130 [0.12–0.16] | — | hand-off | 45.6 / 45.8 |
| go_router | 0.920 [0.91–0.94] | 0.270 [0.26–0.28] | 3.41× | 0.010 [0.01–0.01] | ≥92× | native | 111.3 / 18.8 |
| wonderous | 0.690 [0.67–0.81] | 0.160 [0.15–0.20] | 4.31× | 0.010 [0.01–0.02] | ≥69× | native | 82.3 / 19.0 |
| gallery | 4.090 [4.03–4.30] | 4.160 [4.11–4.32] | 0.98× | 4.170 [4.06–4.70] | — | hand-off | 434.9 / 438.9 |
| lottie | 0.590 [0.59–0.67] | 0.170 [0.16–0.35] | 3.47× | 0.010 [0.01–0.01] | ≥59× | native | 83.0 / 18.5 |
| flutter_svg | 0.140 [0.14–0.15] | 0.030 [0.03–0.04] | 4.67× | 0.010 [0.00–0.01] | ≥14× | native | 37.7 / 17.8 |
| samples | 0.100 [0.10–0.12] | 0.010 [0.01–0.01] | 10.00× | 0.010 [0.01–0.02] | ≥10× | native | 23.8 / 18.3 |

The four hand-off rows (provider, flutter_hooks, flutter_bloc, gallery) time `dart format` run by dartgo, so they show no speed-up, cached or not. Their gaps are inside the noise.

## Analyze (one cold stock, five warm-stock/dartgo pairs, then five cached runs)

| Project | Cold Flutter seconds | Warm Flutter seconds | dartgo seconds, no cache | vs cold | vs warm | dartgo fill seconds | dartgo seconds, cached | dartgo peak MiB, no cache / cached |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| provider | 16.150 | 2.240 [2.20–2.41] | 3.800 [3.73–5.49] | 4.25× | 0.59× | 3.990 | 0.000 [0.00–0.00] | 2036.5 / 17.3 |
| flutter_hooks | 14.560 | 2.010 [1.96–2.29] | 3.390 [3.37–4.46] | 4.29× | 0.59× | 3.400 | 0.000 [0.00–0.00] | 1902.3 / 17.6 |
| flutter_bloc | 9.430 | 1.650 [1.64–1.81] | 2.240 [2.15–2.96] | 4.21× | 0.74× | 2.290 | 0.000 [0.00–0.00] | 1176.0 / 17.0 |
| go_router | 16.150 | 2.220 [2.20–2.39] | 4.330 [4.30–5.22] | 3.73× | 0.51× | 4.420 | 0.010 [0.00–0.01] | 1907.1 / 19.2 |
| wonderous | 19.220 | 2.520 [2.48–2.72] | 5.360 [5.23–5.58] | 3.59× | 0.47× | 6.210 | 0.010 [0.01–0.01] | 2955.3 / 20.6 |
| gallery | 27.890 | 2.630 [2.57–2.69] | 10.730 [10.55–12.27] | 2.60× | 0.25× | 11.950 | 0.010 [0.01–0.01] | 3642.1 / 27.8 |
| lottie | 19.530 | 2.580 [2.49–2.78] | 5.330 [4.87–6.50] | 3.66× | 0.48× | 5.080 | 0.010 [0.01–0.01] | 2562.8 / 22.7 |
| flutter_svg | 10.270 | 1.920 [1.86–2.23] | 2.570 [2.50–3.31] | 4.00× | 0.75× | 2.630 | 0.010 [0.01–0.01] | 1313.8 / 18.7 |
| samples | 14.610 | 2.510 [2.04–6.38] | 3.600 [3.41–4.58] | 4.06× | 0.70× | 4.480 | 0.000 [0.00–0.00] | 1955.5 / 16.8 |

Cold Flutter is one run per project. The fill run analyzes and writes the cache; it
cost up to 1.22 s more than the median run with the cache off (gallery 11.95 s against
10.73 s), and on lottie it was faster. Cached runs print the same output from the cache.

## Test (run 1 and runs 2–3 separately)

| Project | Stock run 1 seconds | dartgo run 1 seconds | Speed-up run 1 | Stock runs 2–3 seconds | dartgo runs 2–3 seconds | Speed-up warm | dartgo peak MiB, run 1 / warm |
|---|---:|---:|---:|---:|---:|---:|---:|
| provider | 32.260 | 23.020 | 1.40× | 17.550 [17.03–18.07] | 6.510 [6.38–6.64] | 2.70× | 1047.3 / 471.6 |
| flutter_hooks | 48.640 | 24.540 | 1.98× | 32.695 [32.52–32.87] | 7.965 [7.83–8.10] | 4.10× | 978.6 / 335.8 |
| flutter_bloc | 11.410 | 10.710 | 1.07× | 12.190 [11.58–12.80] | 4.180 [4.16–4.20] | 2.92× | 444.4 / 288.5 |
| go_router | 67.880 | 39.220 | 1.73× | 51.615 [51.20–52.03] | 21.305 [20.85–21.76] | 2.42× | 1097.9 / 557.8 |
| wonderous | not run | not run | — | not run | not run | — | — / — |
| gallery | 36.860 | 42.710 | 0.86× | 26.775 [26.74–26.81] | 25.255 [24.80–25.71] | 1.06× | 754.9 / 652.4 |
| lottie | 102.170 | 95.770 | 1.07× | 86.605 [86.49–86.72] | 76.920 [75.95–77.89] | 1.13× | 1014.4 / 530.4 |
| flutter_svg | 27.050 | 24.810 | 1.09× | 18.025 [17.27–18.78] | 11.540 [11.50–11.58] | 1.56× | 725.8 / 596.4 |
| samples | 21.820 | 22.070 | 0.99× | 6.635 [6.57–6.70] | 3.500 [3.50–3.50] | 1.90× | 954.5 / 346.2 |

Gallery's first run was slower than stock (0.86×), and its repeat runs gained little (1.06×; 22.8× in the v0.4.0 run). Five of its seven test files do not compile on Flutter 3.50.1. In all three runs stock also reported an extra `Error: The Dart compiler exited unexpectedly.` on the loading test of `test/l10n_test.dart`, the first file it compiles: with `-j 2`, `theme_test.dart` failed to compile and stock shut its compiler down before `l10n_test.dart`'s suite had started. That file's test still ran and passed in both tools, and both exited 1. The error depends on timing: a separate check on the same host reproduced it with `-j 2` but not with `-j 1`, and it did not appear in the v0.4.0 run. dartgo does not report it, and the published v0.4.2 binary gives the same 7 records, so this is not new in v0.5.0. [test.md](test.md#known-differences-from-stock) lists it. Wonderous has no `test/*_test.dart`; the harness skips its tests. Lottie runs every file in its own tester process because the files load fonts, so it gains the least.

## Correctness: every measured pair

Format and analyze output was compared line by line on stdout and stderr, after removing
only the elapsed-time text (and, for format, dartgo's hand-off line). The fill and cached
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

### Every hand-off line (verbatim; identical repetitions grouped)

Only the format command handed off, on code in the pre-3.7 short style. Each line below
appeared in all twelve format runs of its project (the warm-up, the five paired, the fill
and the five cached).

```text
provider:      dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 2.12, below 3.7), which is not ported
flutter_hooks: dartgo: handing off to dart format: example/lib/custom_hook_function.dart uses the short style (language version 3.6, below 3.7), which is not ported
flutter_bloc:  dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 3.0, below 3.7), which is not ported
gallery:       dartgo: handing off to dart format: lib/codeviewer/code_displayer.dart uses the short style (language version 3.1, below 3.7), which is not ported
```

## Artifacts and limitations

Raw measurements: [v0.5.0-linux.jsonl](benchmarks/v0.5.0-linux.jsonl). Each record contains project, tool, command, run, elapsed seconds, peak MiB and exit. dartgo's paired runs have numeric `run` values; its cache runs are `fill` and `cached-1` to `cached-5`. Default sweep: 345 records (9 × 33 format/analyze records plus 8 × 6 test records); there are no supplemental records. Raw output streams, reporter JSON and diffs are not part of this repository.

Timing distributions include shared-host noise and asymmetrical test caches. This run and the v0.4.0 run were on different hosts and CPU architectures, so they are not a before/after comparison of dartgo builds.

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
