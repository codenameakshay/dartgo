# Benchmarks

dartgo against the stock commands on nine public Flutter projects, on Flutter 3.50.1
(Dart 3.14.0). Every number here was measured; the raw runs are in
[benchmarks/v0.2.0-rc1-linux.jsonl](benchmarks/v0.2.0-rc1-linux.jsonl). They were taken
with the v0.2.0-rc1 build; v0.2.0 adds correctness fixes on top of it and no performance
changes.

In short:

- **Correctness:** in all 114 measured pairs dartgo exited with the same code as the stock
  command; analyzer diagnostics and normalized test results were identical.
- **Analyze:** faster than a cold `flutter analyze` (what CI sees) on seven of eight
  natively analyzed projects; slower than a warm one on most.
- **Test:** the first run in a fresh checkout, what CI sees, is 0.7x to 1.3x the speed of
  `flutter test`; repeat runs, which reuse dartgo's compiled test programs, are faster.
- **Format:** about 2x faster on code in the current style.

## Machine, build and method

- Ubuntu 24.04.4 LTS, Linux 6.8.0-117-generic x86_64, KVM VM. CPU model: AMD EPYC, family 26/model 2. `nproc`: **4**. RAM: **8,130,932 KiB** (7.75 GiB), swap: 2 GiB. GNU `/usr/bin/time` was already installed.
- Flutter **3.50.1**, framework `ae9b586f34a8443573f82ef57c3bf914a908cbf7`, engine revision `4d35714800b9266b6693a58e1225ecd7e9e45ed7`; Dart **3.14.0** (linux_x64). Analytics disabled using `flutter config --no-analytics`.
- Built tree: `a75e1edf429c732c74ab266d1f8cbfcdb736a151`. Go **1.27.0**. `dartgo version`: `dartgo v0.2.0-rc1 (fast path for Dart SDK 3.14.0, dart_style 3.1.14)`. Binary SHA-256: `ad88151bd9809eb31dc84b6a90b6452c576988cbd0c48d36398094fe515f984b`.

```sh
git clone --depth 1 -b 3.50.1 https://github.com/flutter/flutter.git ~/flutter-3.50.1
export PATH="$HOME/bin:$HOME/flutter-3.50.1/bin:$PATH"
flutter --version
flutter config --no-analytics
dart --version
go build -trimpath -ldflags='-X main.version=v0.2.0-rc1' -o ~/bin/dartgo ./cmd/dartgo
dartgo version
export DARTGO_SDK="$HOME/flutter-3.50.1/bin/cache/dart-sdk"
export CI=true FLUTTER_SUPPRESS_ANALYTICS=true
# For each checkout, sequentially:
flutter pub get
RESULTS="$HOME/work/results.jsonl" bash tool/bench-public.sh <label> <package-dir>
```

The unmodified harness was read before execution. Defaults: one unrecorded format warm-up per tool, then five alternating format pairs; one stock analyze after deleting `~/.dartServer`, three unmeasured stock warm-ups, then five alternating warm-stock/dartgo analyze pairs; three alternating test pairs at `-j 2`, with a JSON file reporter. Each timed command has a 600-second timeout. No timeout occurred. The harness also runs pub get. Projects and commands never ran concurrently; no agents were spawned and no Go code changed.

“Cold” means only the analyzer server cache was removed, not OS/page/pub caches. Test run 1 includes compilation, but stock always runs first and can warm shared artifacts for dartgo. Test runs 2–3 still include command startup/compilation work; no claim of isolated, equally cold machines is made. Warm test medians have only two samples. Rows below show median seconds **[min–max]**; cold/run-1 rows are single samples. Speed-up = stock / dartgo, so below 1× means dartgo is slower. RSS is the **maximum observed peak MiB** of dartgo across the indicated measured runs, including child processes/delegation as captured by GNU time, not Go heap size.

Initial load averages were 3.01/1.10/0.40 and 4.21/1.83/0.70 after setup/build. Project-start one-minute loads ranged 1.66–3.70 during the main sweep. Platform services (lazy filesystem, capture and filesystem watchers) were present and were not stopped. Alternating pairs reduce, but do not eliminate, host/cache noise. Small gaps inside the observed spread are inconclusive. These are end-to-end command measurements, not isolated compiler microbenchmarks or proof of a historical regression.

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

Each repository was cloned with `--depth 1`, then the full exact SHA was fetched with `git fetch --depth 1 origin <SHA>` and checked out detached. All nine benchmarked packages resolved dependencies successfully without manual source/constraint fixes. Flutter pub get automatically added `build/**` analyzer exclusions in provider and Gallery; Gallery also gained exclusions for android, ios, web, windows, macos and linux. Lockfiles changed in Wonderous, Gallery and Lottie. Those setup changes were retained for both tools, not committed to this repository.

**Requested checkout failure:** dnfield/flutter_svg cloned, but fetching the integration report’s SHA failed: `fatal: remote error: upload-pack: not our ref 6944234080980b32f2c12afb98b693d3a55a01e7`. The integration report actually pins that SHA in **flutter/packages**, under `third_party/packages/flutter_svg`, not `packages/flutter_svg` in dnfield/flutter_svg. The flutter_svg measurements here use that documented migrated checkout. There is no measurement claimed for the unavailable requested repository/SHA combination.

## Format (five measured pairs)

| Project | Stock dart seconds | dartgo seconds | Speed-up | Path | dartgo peak MiB |
|---|---:|---:|---:|---|---:|
| provider | 0.100 [0.09–0.11] | 0.120 [0.11–0.13] | 0.83× | hand-off | 69.1 |
| flutter_hooks | 0.080 [0.08–0.10] | 0.110 [0.11–0.12] | 0.73× | hand-off | 71.2 |
| flutter_bloc | 0.050 [0.05–0.05] | 0.070 [0.07–0.08] | 0.71× | hand-off | 46.6 |
| go_router | 0.410 [0.39–0.43] | 0.180 [0.16–0.19] | 2.28× | native | 126.6 |
| wonderous | 0.290 [0.28–0.30] | 0.120 [0.11–0.12] | 2.42× | native | 89.8 |
| gallery | 1.850 [1.82–1.97] | 1.820 [1.80–1.89] | 1.02× | hand-off | 470.3 |
| lottie | 0.260 [0.25–0.27] | 0.120 [0.12–0.13] | 2.17× | native | 64.6 |
| flutter_svg | 0.070 [0.06–0.07] | 0.040 [0.03–0.04] | 1.75× | native | 38.2 |
| samples | 0.050 [0.05–0.06] | 0.030 [0.02–0.03] | 1.67× | native | 22.4 |

## Analyze (one cold stock, five warm-stock/dartgo pairs)

| Project | Cold Flutter seconds | Warm Flutter seconds | dartgo seconds | vs cold | vs warm | Path | dartgo peak MiB |
|---|---:|---:|---:|---:|---:|---|---:|
| provider | 9.600 [9.60–9.60] | 4.590 [4.21–5.60] | 4.500 [4.34–4.81] | 2.13× | 1.02× | native | 2080.7 |
| flutter_hooks | 7.560 [7.56–7.56] | 3.160 [1.18–4.68] | 4.560 [4.22–5.30] | 1.66× | 0.69× | native | 2148.7 |
| flutter_bloc | 4.440 [4.44–4.44] | 3.960 [3.73–4.33] | 5.270 [4.87–5.79] | 0.84× | 0.75× | native | 1935.7 |
| go_router | 7.930 [7.93–7.93] | 0.850 [0.82–0.88] | 0.870 [0.84–0.91] | 9.11× | 0.98× | hand-off | 89.4 |
| wonderous | 10.450 [10.45–10.45] | 2.410 [1.88–6.84] | 5.650 [5.61–6.22] | 1.85× | 0.43× | native | 3268.1 |
| gallery | 14.750 [14.75–14.75] | 1.050 [0.94–1.07] | 15.540 [15.02–17.25] | 0.95× | 0.07× | native | 4373.3 |
| lottie | 10.900 [10.90–10.90] | 2.570 [1.40–4.97] | 5.390 [5.18–5.57] | 2.02× | 0.48× | native | 2564.0 |
| flutter_svg | 5.830 [5.83–5.83] | 4.280 [3.29–4.72] | 3.300 [3.12–3.48] | 1.77× | 1.30× | native | 1343.6 |
| samples | 8.120 [8.12–8.12] | 7.420 [6.99–7.97] | 4.750 [4.38–5.08] | 1.71× | 1.56× | native | 2156.6 |

Cold Flutter is one run per project. Gallery got four more cold runs (below): their
median with this one is 15.71 s, which the README uses; against it dartgo is 1.01×.

## Test (run 1 and runs 2–3 separately)

| Project | Stock run 1 seconds | dartgo run 1 seconds | Speed-up run 1 | Stock runs 2–3 seconds | dartgo runs 2–3 seconds | Speed-up warm | Path | dartgo peak MiB, run 1 / warm |
|---|---:|---:|---:|---:|---:|---:|---|---:|
| provider | 16.320 [16.32–16.32] | 15.820 [15.82–15.82] | 1.03× | 9.680 [7.85–11.51] | 4.485 [4.38–4.59] | 2.16× | native | 1125.4 / 726.0 |
| flutter_hooks | 24.160 [24.16–24.16] | 18.030 [18.03–18.03] | 1.34× | 18.895 [18.21–19.58] | 7.860 [7.50–8.22] | 2.40× | native | 1250.1 / 565.4 |
| flutter_bloc | 11.900 [11.90–11.90] | 15.800 [15.80–15.80] | 0.75× | 6.045 [6.02–6.07] | 3.315 [3.24–3.39] | 1.82× | native | 865.5 / 409.8 |
| go_router | 37.020 [37.02–37.02] | 29.510 [29.51–29.51] | 1.25× | 28.360 [25.34–31.38] | 14.980 [13.79–16.17] | 1.89× | native | 1224.6 / 568.2 |
| wonderous | not run | not run | — | not run | not run | — | not run | — / — |
| gallery | 25.000 [25.00–25.00] | 33.420 [33.42–33.42] | 0.75× | 14.815 [14.62–15.01] | 32.160 [31.14–33.18] | 0.46× | hand-off | 921.6 / 889.2 |
| lottie | 47.520 [47.52–47.52] | 54.340 [54.34–54.34] | 0.87× | 41.380 [41.30–41.46] | 43.345 [43.00–43.69] | 0.95× | native | 1251.4 / 581.7 |
| flutter_svg | 13.650 [13.65–13.65] | 16.000 [16.00–16.00] | 0.85× | 8.360 [8.10–8.62] | 6.670 [6.52–6.82] | 1.25× | native | 922.7 / 528.7 |
| samples | 12.350 [12.35–12.35] | 17.140 [17.14–17.14] | 0.72× | 6.910 [6.51–7.31] | 5.680 [5.52–5.84] | 1.22× | native | 1185.1 / 726.3 |

Wonderous has no `test/*_test.dart`; the harness deliberately skips tests. This is not a successful empty suite and is not a measured test hand-off.

## Correctness: every measured pair

Both format/analyze streams were compared after removing only elapsed-time text and separately accounting for the exact hand-off lines below. Analyzer diagnostic lines were compared exactly, including order and locations. Cold stock and all warm repetitions were also checked for stable diagnostics. Tests used `dartgo test-normalize` on **each** stock/dartgo JSON reporter pair, not just the first run. Non-progress test console lines were also compared as multisets (order ignored); stderr was compared with hand-off lines separated. All comparisons below include failing exits, not just successes.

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

**No exit-code differences, no different analyzer diagnostic lines, no normalized test-result differences, and no other non-time/non-progress console differences were found.** This includes the unrecorded format pair 0. Gallery’s five supplemental/initial cold analyzer outputs and its phase-run diagnostic output also match the ordinary runs after separating timings. The exact additional hand-off stderr lines are the only intentional output differences.

Inherited failures: provider (7), flutter_bloc (10), Wonderous (35), and Gallery (687) have analyzer diagnostics and exit 1. Wonderous format exits 1 on both tools (format changes needed). Gallery tests produce 2 successes and 5 errors per run: unresolved `package:flutter_gen/gen_l10n/...` localization imports and google_fonts FontWeight constant-evaluation errors. Lottie produces 1,583 successes and 34 errors per run from golden-image mismatches. Neither failing suite was patched or rerun to replace unfavorable measurements. The other measured test suites pass. All 24 test pairs normalize successfully, including these failures.

### Every hand-off line (verbatim; identical repetitions grouped)

**provider** — 6 occurrences: `format-dartgo-0.stderr, format-dartgo-1.stderr, format-dartgo-2.stderr, format-dartgo-3.stderr, format-dartgo-4.stderr, format-dartgo-5.stderr`.

```text
dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 2.12, below 3.7), which is not ported
```

**flutter_hooks** — 6 occurrences: `format-dartgo-0.stderr, format-dartgo-1.stderr, format-dartgo-2.stderr, format-dartgo-3.stderr, format-dartgo-4.stderr, format-dartgo-5.stderr`.

```text
dartgo: handing off to dart format: example/lib/custom_hook_function.dart uses the short style (language version 3.6, below 3.7), which is not ported
```

**flutter_bloc** — 6 occurrences: `format-dartgo-0.stderr, format-dartgo-1.stderr, format-dartgo-2.stderr, format-dartgo-3.stderr, format-dartgo-4.stderr, format-dartgo-5.stderr`.

```text
dartgo: handing off to dart format: example/lib/main.dart uses the short style (language version 3.0, below 3.7), which is not ported
```

**go_router** — 5 occurrences: `analyze-dartgo-1.stderr, analyze-dartgo-2.stderr, analyze-dartgo-3.stderr, analyze-dartgo-4.stderr, analyze-dartgo-5.stderr`.

```text
dartgo analyze: handing off to flutter analyze: fix_data YAML is not ported yet
```

**gallery** — 6 occurrences: `format-dartgo-0.stderr, format-dartgo-1.stderr, format-dartgo-2.stderr, format-dartgo-3.stderr, format-dartgo-4.stderr, format-dartgo-5.stderr`.

```text
dartgo: handing off to dart format: lib/codeviewer/code_displayer.dart uses the short style (language version 3.1, below 3.7), which is not ported
```

**gallery** — 3 occurrences: `test-dartgo-1.stderr, test-dartgo-2.stderr, test-dartgo-3.stderr`.

```text
dartgo test: handing the run to flutter test: compile of /home/user/work/out/rc1/gallery/.dart_tool/dartgo_test/child0.dart failed:
```

### Gallery: repeated cold measurements and phase split

After the complete project sweep, four additional stock invocations each deleted `~/.dartServer` immediately before analysis. These supplement, rather than replace, the harness cold run; no project benchmark ran alongside them. The raw JSONL uses run labels `cold-extra-1` through `cold-extra-4`.

The five cache-cleared Flutter samples are 14.75, 14.56, 15.71, 16.04, 17.19 seconds: **15.710 [14.56–17.19]**. The five default dartgo samples are **15.540 [15.02–17.25]**. Against the repeated cold median, speed-up is **1.01×**. The default cold sample alone suggests a 5% penalty, but the repeated cold ranges overlap substantially and their medians differ by only 1%. A slowdown versus cold stock is therefore **inconclusive**, not confirmed. The much slower result versus warm stock (1.050 seconds median) is clear in this run. No comparison against an older dartgo build was performed.

`cmd/dartgo/diags_timing.go` provides `DARTGO_PHASE_TIMINGS=1`; `--dartgo-verbose` is not a supported native analyzer option. One separate invocation used `DARTGO_PHASE_TIMINGS=1 DARTGO_CPUPROFILE=<path> dartgo analyze --no-pub` under GNU time, then `go tool pprof -top`. This instrumented run is excluded from all headline medians and RSS values above.

```text
dartgo phase=load root="/home/user/work/out/rc1/gallery" wall=159.36575ms
dartgo phase=link root="/home/user/work/out/rc1/gallery" wall=13.075741668s
dartgo phase=analysis root="/home/user/work/out/rc1/gallery" wall=15.887231526s
687 issues found. (ran in 29.1s)
```
GNU time (wall seconds, peak KiB; the preceding exit-1 notice reflects diagnostics):
```text
Command exited with non-zero status 1
29.42 3870536
```
A second invocation enabled phase timings only, without CPU profiling (also excluded from headline statistics):
```text
dartgo phase=load root="/home/user/work/out/rc1/gallery" wall=334.786687ms
dartgo phase=link root="/home/user/work/out/rc1/gallery" wall=5.558064611s
dartgo phase=analysis root="/home/user/work/out/rc1/gallery" wall=14.269296937s
687 issues found. (ran in 20.2s)
Command exited with non-zero status 1
20.30 4283860
```
CPU profile (top entries; profiling perturbs timing):
```text
File: dartgo
Build ID: 2ccef3b7fa7abff207f38f1fb1487becca84605d
Type: cpu
Time: 2026-11-30 20:12:25 UTC
Duration: 29.15s, Total samples = 63.47s (217.72%)
Showing nodes accounting for 43.92s, 69.20% of 63.47s total
Dropped 2922 nodes (cum <= 0.32s)
      flat  flat%   sum%        cum   cum%
     5.65s  8.90%  8.90%      5.65s  8.90%  runtime.memclrNoHeapPointers
     4.36s  6.87% 15.77%      9.98s 15.72%  runtime.tryDeferToSpanScan
     4.23s  6.66% 22.44%      4.23s  6.66%  runtime.spanClass.sizeclass (inline)
     2.22s  3.50% 25.93%      2.24s  3.53%  internal/runtime/gc/scan.scanSpanPackedAVX512
     2.09s  3.29% 29.23%      2.09s  3.29%  runtime.memmove
     1.63s  2.57% 31.79%      1.63s  2.57%  runtime.heapSetTypeSmallHeader (inline)
     1.27s  2.00% 33.80%      3.99s  6.29%  runtime.scanObjectsSmall
     1.17s  1.84% 35.64%      1.20s  1.89%  runtime.(*mspan).moveInlineMarks
     1.05s  1.65% 37.29%     14.96s 23.57%  runtime.scanSpan
     1.02s  1.61% 38.90%      1.27s  2.00%  runtime.(*itabTableType).find
```

Interpretation: load is small; linking and analysis dominate both instrumented executions. The CPU profile attributes 8.90% of samples to memory clearing, 15.72% cumulatively to `runtime.tryDeferToSpanScan`, and 23.57% cumulatively to `runtime.scanSpan` (overlapping cumulative costs must not be added). This suggests substantial allocation/garbage-collection overhead rather than command startup alone. The phase boundaries map to graph discovery, `linkContext`, and per-library analysis in `cmd/dartgo/diags_analyze.go`. The 29.42-second profiled execution and 20.30-second timing-only execution differ from the default 15.54-second median; neither replaces that result or establishes an exact causal speedup. Other commands were not profiled, so ratios elsewhere are descriptive timings, not proven bottleneck attribution.

## Artifacts and limitations

Raw measurements: [v0.2.0-rc1-linux.jsonl](benchmarks/v0.2.0-rc1-linux.jsonl). Each record contains project, tool, command, run, elapsed seconds, peak MiB and exit. Default sweep: 237 records (9 × 21 format/analyze records plus 8 × 6 test records); four supplemental Gallery records make 241. Raw streams, reporter JSON, normalizations, diffs, clone/pub logs and the profile remain in ignored `out/` on this worker; they are not part of this two-file commit.

Remaining: native support for the listed hand-offs, external project failures, and the impossible dnfield/flutter_svg revision/path combination. Timing distributions include shared-host noise and asymmetrical test caches. No historical before/after build comparison, isolated cold-test cache experiment, or broader performance claim is supported by this run.

## Reproduce

```sh
git clone --depth 1 https://github.com/rrousselGit/provider
(cd provider/packages/provider && flutter pub get)
RESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider
```

The script needs GNU time, so it runs on Linux. It deletes `~/.dartServer` to time the cold
`flutter analyze`, then runs 3 unmeasured analyzes to warm the cache before the warm runs.

## Earlier results

v0.1.0 was measured on Flutter 3.47.8 (Dart 3.13.7); its raw runs are in
[benchmarks/v0.1.0-linux.jsonl](benchmarks/v0.1.0-linux.jsonl). Two of its published
summaries were corrected after release: its warm `flutter analyze` runs were taken while
the analysis server's cache was still filling, and its test speed-up was the median of
all runs, mostly repeat runs. This page measures cold and warm analysis separately and
reports the first test run on its own.
