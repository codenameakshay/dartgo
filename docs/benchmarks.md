# Benchmarks

dartgo against the stock commands on eight public Flutter projects. Every number here was
measured; the raw runs are in [benchmarks/v0.1.0-linux.jsonl](benchmarks/v0.1.0-linux.jsonl).

## Setup

- **Machine:** a Linux VM with 4 vCPUs (AMD EPYC, KVM), 7.8 GiB RAM, Ubuntu 24.04, close to
  a GitHub-hosted `ubuntu-latest` runner. Other VM services were running.
- **Tools:** Flutter 3.47.8 (Dart 3.13.7) and dartgo v0.1.0 release candidates. go_router,
  flutter_bloc, provider, flutter_hooks and wonderous were measured with rc2; localsend,
  gitjournal and gallery were measured again with rc3, after fixes that changed their
  results. The changes between rc2 and rc3 do not touch the other five projects' paths.
- **Script:** [`tool/bench-public.sh`](../tool/bench-public.sh), one project at a time.
  - Format: `dart format --output=none --set-exit-if-changed .` and the same arguments to
    `dartgo format`. One warm-up pair, then 5 alternating pairs.
  - Analyze: `flutter analyze --no-pub` once after deleting `~/.dartServer` (cold), then
    5 runs of `dartgo analyze --no-pub`. The script also records warm `flutter analyze`
    runs, after 3 unmeasured runs that fill the cache.
  - Test: `flutter test --no-pub -j 2` and `dartgo test --no-pub -j 2`, 3 alternating
    pairs, with no warm-up. Run 1 and runs 2-3 are reported separately.
- **Numbers:** median wall-clock seconds. Speed-up is stock time divided by dartgo time.
  Memory is the peak resident size of the command's process, from GNU time.

| Project | Commit | Package | Dart files (lib, test) |
| --- | --- | --- | --- |
| [flutter/packages](https://github.com/flutter/packages) | `8783af41` | `packages/go_router` | 24, 36 |
| [felangel/bloc](https://github.com/felangel/bloc) | `3a123e21` | `packages/flutter_bloc` | 10, 9 |
| [rrousselGit/provider](https://github.com/rrousselGit/provider) | `3ed4c6d6` | `packages/provider` | 14, 20 |
| [rrousselGit/flutter_hooks](https://github.com/rrousselGit/flutter_hooks) | `1c478218` | `packages/flutter_hooks` | 29, 46 |
| [localsend/localsend](https://github.com/localsend/localsend) | `44f48f18` | `app` | 280, 30 |
| [gskinnerTeam/flutter-wonderous-app](https://github.com/gskinnerTeam/flutter-wonderous-app) | `30ccc36a` | `.` | 193, 0 |
| [GitJournal/gitjournal](https://github.com/GitJournal/gitjournal) | `c8a67e09` | `.` | 235, 43 |
| [flutter/gallery](https://github.com/flutter/gallery) | `d12640d4` | `.` | 237, 8 |

## Correctness

In every pair, dartgo exited with the same code as the stock command, `dartgo analyze`
printed the same diagnostics, and `dartgo format` reported the same files. The normalized
test results (file, test, result, skipped) were the same in all 24 test pairs. The only
other differences were elapsed times, test progress and ordering lines, and the one-line
hand-off notice on stderr when dartgo handed a run to the stock command.

## Analyze

| Project | flutter analyze, cold | dartgo analyze | vs cold | dartgo peak memory |
| --- | --- | --- | --- | --- |
| provider | 10.10 s | 4.29 s | 2.4x | 2.0 GiB |
| wonderous | 17.72 s | 6.63 s | 2.7x | 3.3 GiB |
| localsend | 15.69 s | 6.04 s | 2.6x | 3.6 GiB |
| flutter_hooks | 13.28 s | 6.26 s | 2.1x | 2.0 GiB |
| flutter_bloc | 8.30 s | 5.72 s | 1.5x | 2.1 GiB |
| gitjournal | 13.02 s | 5.94 s | 2.2x | 3.2 GiB |
| gallery | 13.45 s | 12.42 s | 1.1x | 4.2 GiB |
| go_router | 14.62 s | hands off | | |

- **Cold** is the first `flutter analyze` with no analysis server cache. That is what a
  CI job without a cached `~/.dartServer` sees. dartgo keeps no cache, so all its runs
  cost the same.
- **Warm runs: correction.** The first version of this page also compared dartgo with a
  warm `flutter analyze` and reported dartgo about 2x faster on small and medium
  projects. Those warm runs started right after the cold run, while the analysis
  server's cache was still filling over the next 2 to 4 runs, so they overstated
  dartgo's lead. A re-run on a clean VM of the same size, with dartgo v0.1.2, measured a
  fully warm `flutter analyze` at 1.4 s on provider (dartgo 3.3 s) and 3.1 s on localsend
  (dartgo 4.9 s). Once the cache is warm, `flutter analyze` is faster than dartgo.
  `tool/bench-public.sh` now warms the cache before it measures warm runs.
- dartgo holds the whole program in memory while it analyzes: 2 to 4.2 GiB here.
  GNU time does not count the analysis server, which runs as a separate process, so the
  stock memory is not comparable and is left out.
- go_router ships `fix_data` YAML, which dartgo does not analyze yet, so it hands off.

## Test

| Project | flutter test, run 1 | dartgo test, run 1 | Speed-up | flutter test, runs 2-3 | dartgo test, runs 2-3 | Speed-up |
| --- | --- | --- | --- | --- | --- | --- |
| localsend | 25.99 s | 20.54 s | 1.3x | 18.27 s | 7.16 s | 2.6x |
| flutter_hooks | 38.68 s | 32.33 s | 1.2x | 27.10 s | 10.93 s | 2.5x |
| provider | 19.10 s | 17.35 s | 1.1x | 10.49 s | 4.94 s | 2.1x |
| go_router | 43.34 s | 31.49 s | 1.4x | 29.61 s | 16.47 s | 1.8x |
| flutter_bloc | 11.73 s | 14.37 s | 0.8x | 5.23 s | 2.90 s | 1.8x |
| gitjournal | 62.36 s | 85.75 s | 0.7x, hands off | 58.57 s | 76.81 s | 0.8x, hands off |
| gallery | 19.39 s | 27.22 s | 0.7x, hands off | 10.81 s | 24.96 s | 0.4x, hands off |

Run 1 is the first `test` run after `pub get`: what a CI job sees in a fresh checkout.
Runs 2-3 reuse what each tool cached on run 1 (dartgo its compiled test programs in
`.dart_tool`); the mean of the
two is shown. **Correction:** the first version of this page reported the median of all
three runs (1.8x to 2.8x), which is mostly the repeat runs and overstates the speed-up a
CI job gets.

gitjournal's and gallery's test suites do not compile on Flutter 3.47.8, with stock
`flutter test` either (stale dependencies and removed APIs). dartgo compiles once, then
hands the run to `flutter test`, so those runs cost a failed compile more than stock.
wonderous has no tests.

## Format

| Project | dart format | dartgo format | Speed-up |
| --- | --- | --- | --- |
| wonderous | 0.31 s | 0.13 s | 2.4x |
| go_router | 0.59 s | 0.25 s | 2.4x |
| localsend | 0.90 s | 0.39 s | 2.3x |
| gallery | 1.43 s | 1.48 s | hands off |
| gitjournal | 0.30 s | 0.33 s | hands off |
| provider | 0.09 s | 0.11 s | hands off |
| flutter_hooks | 0.07 s | 0.10 s | hands off |
| flutter_bloc | 0.04 s | 0.07 s | hands off |

The last five contain code in the short style (language version below 3.7), which is not
ported, so dartgo hands the whole run to one `dart format`. That costs about 0.03 s more.

## Reproduce

```sh
git clone --depth 1 https://github.com/rrousselGit/provider
(cd provider/packages/provider && flutter pub get)
RESULTS=results.jsonl tool/bench-public.sh provider provider/packages/provider
```

The script needs GNU time, so it runs on Linux. It deletes `~/.dartServer` to time the cold
run.
