# Caching the build_runner build script

## On your machine: `dartgo build-runner`

`dartgo build-runner [args]` runs `dart run build_runner [args]`, with the same output and exit
code. Before that, it puts a compiled build script into the checkout if another checkout with
the same packages already has one.

```sh
flutter pub get
dartgo build-runner build
```

A small package with json_serializable took 14.2 s in the first worktree and 4.6 s in the
second, on an 18-core Mac with Dart 3.14.4 and build_runner 2.17.2. Most of the 4.6 s is
`dart run`, which compiles the build_runner command itself in each checkout.

- **Key:** the OS and architecture, the Dart SDK, `pubspec.lock`, `package_config.json`,
  `build.yaml`, the `--enable-experiment` options, and the `build.yaml` and `lib/` of each
  local package that has builders.
- **Another path is safe here.** The depfile has absolute paths, which is why the cache for CI
  below needs the path in its key. dartgo stores the files by package instead, and writes a
  depfile with the paths of the checkout it restores to. So build_runner checks the files of
  that checkout, and compiles if one differs.
- **What is stored:** the script of a build that exits with 0, unless one of its files changed
  during the compile. An entry that no run used for 30 days is deleted.
- **Two commands in one checkout:** `build`, `test` and `clean` wait for each other. `watch`,
  `serve`, `run` and `daemon` do not keep others waiting: build_runner settles that itself.
- **Before `pub get`:** the first build in the checkout compiles, because the packages are not
  known yet.
- **build_runner before 2.9** compiles as before.

`--dartgo-verbose` says whether the script came from the cache, or why it was not cached.

| Environment variable | Effect |
| --- | --- |
| `DARTGO_BUILD_RUNNER_CACHE=<dir>` | Where the cache is. The default is `dartgo/build_runner` in the user's cache folder. |
| `DARTGO_NO_BUILD_RUNNER_CACHE=1` (or `true`) | Does not read or write the cache. Commands in one checkout still take turns. |

The rest of this page is about caching the script between CI runs, with the action's
`cache-build-runner` input.

## Answer

- **Yes, restoring the cache skips the build-script compile on a fresh clone.** build_runner 2.16.2 (pana) and 2.17.1 (lichess) both reused a restored `.dart_tool/build/entrypoint/build.dart.aot`. This held in every run where the project path, the pub cache path and the SDK were the same as when the cache was saved. That includes a fresh clone with new mtimes on every file (scenario 1), and a pub cache that was deleted and downloaded again (scenario 4).
- **Why it works:** build_runner checks an md5 of the *contents* of every file in its depfile, not their mtimes. The depfile lists the pub-cache sources of the builders, the project's `.dart_tool/package_config.json` and the generated `build.dart`. All of these are absolute paths. A fresh clone plus `pub get` writes the same bytes at the same paths, so the digest matches.
- **Which directories to cache:**
  - `.dart_tool/build/entrypoint` (about 6 MB zstd). This is the one that matters. It skips the AOT compile: 16.5–17 s on pana and 17–20 s on lichess on this machine.
  - `.dart_tool/dartdev` (about 11 MB zstd), restored the normal way (mtimes kept). This is optional and saves about 2 s more. In Dart 3.14, `dart run` keeps its snapshot here. `.dart_tool/pub/bin` is never created. Pub decides freshness by **mtime**, not contents, so after `pub get` the restored snapshot is always older than `package_config.json`. It does not hit. But pub recompiles it incrementally from the restored dill: 0.9–1.2 s instead of 2.8–3.4 s.
  - All of `.dart_tool/build` (6.0–6.4 MB zstd) also restores the asset graph. pana commits its generated files, so its build becomes a no-op (3.2 s). lichess does not commit them, so build_runner regenerates all 162 files, and the result is no faster than caching the entrypoint alone.
- **Cache key:** OS and architecture, a hash of the `dart --version` output, **the absolute workspace path**, the job id (so two jobs that build different packages don't share one entry) and `hashFiles('**/pubspec.lock')`. Do not leave out the path (see the correctness failure below).
  - A key that is only a prefix match (`restore-keys`) is safe for the entrypoint at the same path. build_runner checks contents, so a stale entrypoint just recompiles (scenario 6).
  - pana does not commit `pubspec.lock`. For a package like that, restore the cache after `pub get` and key it on the resolved lock. With the action, this means placing the action step after `pub get`.
- **Time saved:**

  | Project | Cold | Entrypoint (a) | Entrypoint + dartdev (a+b) | Saved with a+b |
  |---|---|---|---|---|
  | pana | 22.9 s | 6.3 s | 4.3 s | 18.6 s (81%) |
  | lichess | 36.8 s | 17.6 s | 16.4 s | 20.4 s (55%) |

  These are medians of 3 runs on a 4-core x86 machine. The earlier profile's ARM machine took 42–53 s for this compile, so the saving there would be about 2.5× larger.
- **Wrong output: none in scenarios 0–6.** Every cached build's generated files matched the reference. For scenario 6, they matched a clean cold build with the same change.
- **Correctness failure (not in the original scenario list, found while checking scenario 5):** the cache gives a stale hit if you restore it **at a different path on a machine where the original checkout still exists**. The depfile still points at the old checkout's `package_config.json` and `build.dart`. If those files are still there and unchanged, the digest matches, whatever the new checkout contains.
  - Test: the original checkout stayed in place. A second clone was made at another path with `json_serializable` pinned to 6.14.1, and the cache was restored there.
  - A clean build of that clone **fails**: json_serializable 6.14.1 does not compile against source_helper 1.4.0 (exit 78).
  - The cached build **succeeded** (exit 0, wrote 11 outputs). It ran the old 6.15.2 builder code without recompiling.
  - GitHub-hosted runners start from a clean machine, so the old path never exists, and scenario 5 is a safe miss there. Self-hosted or persistent runners are at risk. Putting the workspace path in the key prevents it.
- **Unsafe workaround to avoid:** `tar -m` (or `touch`) after `pub get`, or running the cached snapshot directly, makes `dart run` skip its compile. It saves another 0.3–0.5 s. But pub then trusts mtimes alone.
  - With the lock changed (`io` 1.1.0 → 1.0.5), pub ran a CLI snapshot still compiled against `io` 1.1.0 (scenario 6(iii)).
  - The output was still correct, because build_runner did recompile the build script. But the CLI that ran was stale.
  - Use this workaround only with an exact key match and no `restore-keys` fallback.

## Results

Wall time is the median of 3 runs of `dart run build_runner build --verbose --verbose-durations`. Individual runs are in brackets. "dart run overhead" is wall time minus the "Built with … in Xs" that build_runner reports. Peak RSS is from GNU time (largest process in the tree). "Output identical" compares the whole tree, without `.git`, `.dart_tool` and pub get's timestamped `.flutter-plugins-dependencies`, against the scenario-0 reference. For scenario 6, it is compared against a cold build with the same change.

| # | Scenario | Project | Wall (median) [runs] | dart run overhead | Peak RSS | Build script recompiled | `dart run` recompiled CLI | Output identical |
|---|---|---|---|---|---|---|---|---|
| 0 | Baseline cold | pana | 22.9 s [22.0, 22.9, 24.1] | 2.8 s | 668 MB | yes (16.7 s) | yes | yes (and equal to the committed `.g.dart`) |
| 0 | Baseline cold | lichess | 36.8 s [36.8, 38.2, 33.9] | 3.0 s | 1942 MB | yes (19.0 s) | yes | yes |
| 1 | Entrypoint (a) | pana | 6.3 s [6.1, 6.3, 6.5] | 3.2 s | 522 MB | **no** | yes (full) | yes |
| 1 | Entrypoint (a) | lichess | 17.6 s [17.6, 17.5, 17.6] | 3.4 s | 1970 MB | **no** | yes (full) | yes |
| 2 | (a) + dartdev snapshot (b) | pana | 4.3 s [4.3, 4.2, 4.3] | 1.0 s | 505 MB | **no** | yes (incremental) | yes |
| 2 | (a) + (b) | lichess | 16.4 s [16.1, 16.4, 19.8] | 1.2 s | 1946 MB | **no** | yes (incremental) | yes |
| 3 | Whole `.dart_tool/build` (c) | pana | 3.2 s [3.2, 3.2, 3.2] | 3.1 s | 474 MB | **no** | yes (full) | yes (all 128 inputs "skipped") |
| 3 | (c) | lichess | 20.7 s [19.4, 21.8, 20.7] | 4.0 s | 2033 MB | **no** | yes (full) | yes (162 missing files regenerated) |
| 4 | Cold pub cache, (a) + (b) | pana | 3.9 s [4.1, 3.9, 3.8] | 0.9 s | 508 MB | **no** | yes (incremental) | yes |
| 4 | Cold pub cache, (a) + (b) | lichess | 14.6 s [15.5, 14.4, 14.6] | 1.0 s | 1954 MB | **no** | yes (incremental) | yes |
| 5 | Different path, (a) + (b) | pana | 20.6 s [20.3, 20.6, 20.9] | 0.6 s | 665 MB | yes (miss) | yes (incremental) | yes |
| 5 | Different path, (a) + (b) | lichess | 34.2 s [31.3, 34.2, 35.2] | 0.6 s | 1963 MB | yes (miss) | yes (incremental) | yes, for every generated file* |
| 6(i) | json_serializable 6.15.2 → 6.15.1, (a) + (b) | pana | 20.9 s [20.8, 21.4, 20.9] | 0.6 s | 681 MB | yes | yes | yes |
| 6(i) | same | lichess | 33.4 s [35.8, 33.4, 31.3] | 0.6 s | 1945 MB | yes | yes | yes |
| 6(ii) | `build.yaml` option, (a) + (b) | pana | 4.0 s [3.8, 4.0, 4.0] | 0.9 s | 502 MB | no (not needed) | yes | yes; 5 `.g.dart` changed as expected |
| 6(ii) | same | lichess | 14.9 s [16.0, 14.9, 14.4] | 1.0 s | 1908 MB | no (not needed) | yes | yes; 24 `.g.dart` changed as expected |

\* In scenario 5, lichess differs only in files that `flutter pub get` writes with the project path in them: `build/<hash>/` (l10n stamps), `ios/Flutter/Generated.xcconfig`, `flutter_export_environment.sh` and `ios/Flutter/ephemeral`. All 162 generated Dart files are identical.

Variants and extra checks (1 run unless noted):

| Variant | Project | Wall | dart run overhead | Build script recompiled | CLI recompiled | Output identical |
|---|---|---|---|---|---|---|
| 2 with `tar -m` (3 runs) | pana | 3.4 s [3.6, 3.4, 3.3] | 0.45 s | no | **no** | yes |
| 2 with `tar -m` (3 runs) | lichess | 18.5 s [19.1, 18.2, 18.5]† | 0.73 s | no | **no** | yes |
| 2, run the snapshot directly (3 runs) | pana | 3.4 s [3.4, 3.4, 3.4] | 0.41 s | no | no (bypassed) | yes |
| 2, run the snapshot directly (3 runs) | lichess | 17.4 s [17.4, 18.1, 14.0] | 0.59 s | no | no (bypassed) | yes |
| 2, restored **before** `pub get` | pana / lichess | 3.9 s / 16.9 s | 0.8 / 1.0 s | no | yes (incremental) | yes |
| 2, restored before `pub get`, `tar -m` | pana / lichess | 3.9 s / 21.7 s | 0.9 / 1.2 s | no | yes (incremental) | yes |
| 4 with `tar -m` | pana / lichess | 3.3 s / 16.5 s | 0.4 / 0.8 s | no | no | yes |
| 5 with `tar -m` | pana / lichess | 20.1 s / 35.6 s | 0.2 / 0.2 s | yes (miss) | no | yes* |
| 6(iii) `io` 1.1.0 → 1.0.5, `tar -m` | pana | 21.7 s | 0.2 s | yes | **no: stale CLI ran** | yes |
| 6(iii) same | lichess | 36.2 s | 0.2 s | yes | **no: stale CLI ran** | yes |
| 6(iii) same, mtimes kept | lichess | 38.9 s | 3.4 s | yes | yes (new snapshot depends on `io-1.0.5`) | yes |
| 6(ii) with the whole `.dart_tool/build` (c) | pana / lichess | 6.1 s / 16.6 s | 3.2 / 3.3 s | no | yes | yes (json_serializable re-ran: 5 / 24 outputs) |
| **Different path, old checkout still present, json_serializable 6.15.1** | pana | 6.4 s | 3.3 s | **no: stale hit** | yes | yes (6.15.1 and 6.15.2 output happen to match) |
| **Same, json_serializable 6.14.1** | pana | 6.2 s | 3.3 s | **no: stale hit** | yes | **no: build succeeded; a clean build fails to compile (exit 78)** |

† lichess timings vary by ±2–3 s from run to run, mostly in analysis. That is why `tar -m` (18.5 s) looks slower than scenario 2 (16.4 s), although it skips more work. The dart run overhead column isolates the `dart run` effect: about 3 s for a full compile, about 1 s for an incremental one, about 0.5 s for a hit.

`pub get` itself is not included. With a warm pub cache it took 0.3 s (pana) and 1.4–1.7 s (lichess). With a deleted pub cache (scenario 4) it took 0.8 s (pana, 78 packages) and 7.7–11.3 s (lichess).

## Log evidence

**Build script compile.** A cold build logs a compile step. A cache hit does not log one, and goes straight to the first builder.

Scenario 0, lichess:
```
  compiling builders/aot
  19.04s compiling builders/aot
  …
  Built with build_runner/aot in 33.40s; wrote 210 outputs.
```

Scenario 2, lichess (the first line of the log):
```
  0.00s freezed on 231 inputs; lib/src/model/account/account_pref_types.dart
  …
  Built with build_runner/aot in 14.81s; wrote 210 outputs.
```

Scenario 5 and scenario 6(i) log the compile again:
```
  16.85s compiling builders/aot      (lichess, scenario 5)
  20.18s compiling builders/aot      (lichess, scenario 6(i))
  17.02s compiling builders/aot      (pana, scenario 6(i))
```

The harness also compared the mtime of `build.dart.aot` before and after each build. It changed in exactly the runs that logged a successful compile: 81 of 82 runs agree, and the one exception is the failed 6.14.1 compile, which wrote no snapshot.

**`dart run` compile.** `dart run` says nothing about compiling by default, even on a TTY. `dart run --verbose` prints `Built build_runner:build_runner.` when it compiles. I ran this on a lichess fresh clone after `pub get`:
```
== restore=none:      Built build_runner:build_runner.
== restore=preserved: Built build_runner:build_runner.
== restore=m:         Builds the current package.        (no compile; help text starts)
```
In the timed runs, the harness compared the mtime of `.dart_tool/dartdev/bin/build_runner/bin/build_runner.dart.snapshot` before and after each build.

**Scenario 3, lichess.** The restored asset graph notices the missing outputs and rebuilds them. json_serializable's hidden `.g.part` outputs come back from the cache:
```
  14.60s freezed on 231 inputs: 117 skipped, 114 fixed; …
  0.02s json_serializable on 458 inputs: 458 skipped; spent 0.02s tracking
  0.47s source_gen:combining_builder on 1028 inputs: 980 skipped, 48 fixed; …
  Built with build_runner/aot in 15.76s; wrote 162 outputs.
```
For pana, which commits its outputs, every builder logs `128 skipped`, and the build reports `Built with build_runner/aot in 0.14s; wrote 0 outputs.`

**Scenario 6(ii).** For pana I added `checked: true`, because pana already sets `explicit_to_json: true`. For lichess I added `explicit_to_json: true`. The build script is not recompiled, because builder options are read when the build runs and are not compiled into the script. The outputs change as expected. For example, in lichess `auth_user.g.dart`:
```
<   'user': instance.user,
>   'user': instance.user.toJson(),
```
With the whole `.dart_tool/build` restored, the asset graph sees the config change: `json_serializable on 458 inputs: 116 skipped, 24 output, 24 same, 294 no-op`.

**Scenario 6(iii), the stale `dart run` snapshot with `tar -m`.** After the change, `package_config.json` points to `pub.dev/io-1.0.5`. The reused snapshot's depfile `build_runner.dart.snapshot.d` still lists `pub.dev/io-1.1.0`. When the mtimes are kept, the recompiled snapshot lists `pub.dev/io-1.0.5`.

**Stale cross-path hit.** The restored depfile at the new path still names the old checkout:
```
depfile package_config: /home/user/bench/proj/pana/.dart_tool/package_config.json
depfile json_serializable: json_serializable-6.15.2      (new checkout resolved 6.14.1)
```
Its log has no `compiling builders/aot` line and ends `Built with build_runner/aot in 2.94s; wrote 11 outputs.` A clean build of the same checkout fails instead:
```
E ../../pub-cache/hosted/pub.dev/json_serializable-6.14.1/lib/src/decode_helper.dart:326:16: Error: 'constructorByName' is imported from both 'package:json_serializable/src/utils.dart' and 'package:source_helper/src/constructor_plan.dart'.
```

## How the two freshness checks work

**build_runner** (`lib/src/bootstrap/depfile.dart`, `checkFreshness`):
- The output, depfile and digest must all exist.
- If the `.digest.stamp` file exists, no input may have an mtime after the stamp and up to the digest. This means "changed during the compile".
  - With mtimes kept, the inputs are much newer than the digest, so they pass.
  - With `tar -m`, all five entrypoint files get the same mtime. The check uses "strictly after the stamp", so `build.dart` passes.
- The md5 over the input contents (`_digestPaths`) must equal the stored digest. A missing input hashes as a marker byte, so a file that was deleted or moved counts as a change.
- The depfile has no Dart SDK files. But `package_config.json` contains `generatorVersion` and `flutterVersion`, so changing the SDK version changes the digest. It also contains the absolute `pubCache` and `flutterRoot` paths, so a different pub cache path or Flutter path also misses.

**dartdev** (`pkg/dartdev/lib/src/executable_compiler.dart` at tag 3.14.0, `isSnapshotFresh`):
- The `.snapshot.json` metadata must match the SDK version and the enabled experiments.
- The snapshot's mtime must not be older than `package_config.json`, or than any file in `.snapshot.d`.
- If the snapshot is stale, it recompiles with `--initialize-from-dill <old snapshot> --incremental`. That is why a restored but stale snapshot costs about 1 s instead of about 3 s. The incremental compile picked up the changed `io` version correctly (it is in the new depfile).
- `pub get` always writes `package_config.json` on a fresh clone. So a snapshot restored with its original mtimes never hits, whether it is restored before or after `pub get`. It only hits if it is restored after `pub get` with a newer mtime (`tar -m` or `touch`), and then nothing compares contents.

## Cache sizes

These are `tar --posix` archives compressed with `zstd`, the way `actions/cache` makes them.

| Cache | pana zstd (tar) | lichess zstd (tar) |
|---|---|---|
| (a) `.dart_tool/build/entrypoint` | 5.9 MB (16.4 MB) | 6.1 MB (16.9 MB) |
| (b) `.dart_tool/dartdev` (the real `dart run` snapshot dir; `.dart_tool/pub/bin` does not exist) | 10.8 MB (33.0 MB) | 10.9 MB (33.2 MB) |
| (c) all of `.dart_tool/build` (includes a) | 6.0 MB (17.1 MB) | 6.4 MB (19.9 MB) |

## Method

- **Machine:** Linux 6.8.0-117-generic, x86_64, AMD EPYC (KVM), `nproc` 4, 7.7 GiB RAM, 2 GiB swap. Load average was 0.5–2 during the runs.
- **Flutter:** cloned at tag 3.50.1. `flutter --version`:
  ```
  Flutter 3.50.1 • channel [user-branch] • https://github.com/flutter/flutter
  Framework • revision ae9b586f34 (2 weeks ago) • 2026-11-18 17:01:07 -0800
  Engine • hash 51379e6df48ea8ee7205623b90fe66491cad8df3 (revision 4d35714800) (15 days ago) • 2026-11-18 01:50:07.000Z
  Tools • Dart 3.14.0 • DevTools 2.61.0
  ```
- **Tools:** GNU tar 1.35, zstd 1.5.5, `/usr/bin/time -f '%e %M'`. One build at a time.
- **Projects:**
  - pana @ c28a7c4280c5afbc274a8eecd3000dc9e8b685e1: build_runner 2.16.2, json_serializable 6.15.2, analyzer 14.7.0, 5 `.g.dart` committed plus `lib/src/version.dart`. It does not commit `pubspec.lock`. Every clone resolved the same 78 packages: the lock matched the reference in every scenario 0–5 run.
  - lichess mobile @ f480b38928103f3ba6d5679e34cf544093e42963: build_runner 2.17.1, freezed 4.0.3, json_serializable 6.15.2. 114 `.freezed.dart` + 48 `.g.dart`, not committed.
- **Fresh clone:** `rm -rf` of the project directory, then `git clone` from a local mirror and `git checkout <sha>`, at the same absolute path every time. Every file gets a new mtime.
- **Order:** `flutter pub get`, then restore the cache, then the timed `dart run build_runner build --verbose --verbose-durations`.
- **Pub cache:** I used a separate `PUB_CACHE` at a fixed path. Scenario 4 deleted it with `rm -rf`, so `pub get` downloaded every package again.
- **Saving and restoring:** caches came from scenario 0 run 1. I saved them with `tar --posix -C <proj> -cf - <dir> | zstd`. I restored them with `zstd -dc | tar -x` (mtimes kept, as `actions/cache` does) or `tar -xm`.
- **Scenario 5:** the original project directory was deleted first, to act like a different runner.
- **Scenario 6:**
  - (i) changed `json_serializable` in `pubspec.yaml` to `6.15.1`.
  - (ii) added a builder option in `build.yaml`.
  - (iii) changed `io`, a dependency of the build_runner CLI, to `1.0.5`. pana already lists `io`. For lichess I added it as a dev dependency. I could not change build_runner itself: pana cannot take 2.16.1 (it does not compile against analyzer 14.7) or 2.17 (it needs build 5), and lichess cannot resolve 2.17.0.
  - Each case was also built cold, with no cache, to give the expected output.

## Caveats

- **One machine.** The AOT compile here is 16.5–20 s, against 42–53 s on the ARM machine in `build_runner-profile.md`. The absolute savings scale with that compile time.
- **Restore order.** I followed the order in the task: `pub get` first, then restore. In a typical workflow, `actions/cache` restores before your `pub get` step.
  - Restoring before `pub get` was then checked on the fixture `.github/build_runner_fixture` (Dart 3.14.0, build_runner 2.17.1). It hit in 3 of 3 runs, and the whole run took 2.8–2.9 s. The CI job `action-cache-restore` tests this order on every run.
  - Restoring first does not matter for the entrypoint (it still hit).
  - It means `.dart_tool/dartdev` can never be a full hit. It only gives the incremental recompile.
- **The stale cross-path hit** was tested only on pana, with the original checkout left exactly as it was. Any self-hosted runner that keeps old workspaces of the same repository could hit it. Putting the path in the key closes it.
  - It needs the old checkout's `.dart_tool/build/entrypoint/build.dart` to still exist, not just the checkout. With only a `pub get` in the old checkout, build_runner recompiled, because a missing input changes the digest.
- **Same SDK version string.** The digest does not cover the SDK binaries, only the version strings in `package_config.json`. A snapshot built by another SDK does not trigger a recompile. A Dart 3.13.7 snapshot run under 3.14.0, with the digest untouched, made build_runner 2.17.1 exit 255 (`Wrong full snapshot version`), and it failed again on a second run. So the SDK part of the key prevents a failed build, not just a slow one.
  - The action keys on the output of `dart --version`, which has the version, the build date and the platform. It does not have the SDK revision. So two different SDK builds with the same version line (local engine or custom builds) could still collide.
- **build_runner before 2.9.** The freshness check above (an md5 of the depfile inputs) is in 2.9.0 and later. Older releases (checked 2.4.13) look for the script's asset graph at `.dart_tool/build/<hash>/asset_graph.json`, which this cache does not include. They log `Invalidated precompiled build script due to missing asset graph.` and recompile. The cache is safe there, but gives no speedup.
- **Refresh happens only when the key changes.** `actions/cache` does not save after an exact hit on the primary key, and it saves nothing when the job fails. GitHub removes caches not accessed for 7 days, so an entry that is hit on every run never expires. With no committed `pubspec.lock`, the key never changes. After dependencies change, build_runner then recompiles on every run, with correct output, and the cache stays out of date. The same holds for a change that leaves `pubspec.lock` alone but changes what the build script is compiled from, such as the source of a builder in a path dependency.
- **Variants with 1 run** (`-m` for scenarios 4 and 5, and the restore-before-`pub get` runs) are not medians.
- **6(i) does not change the output.** 6.15.1 and 6.15.2 of json_serializable give the same output for both projects. So 6(i) shows that the build script recompiles, but not that the output changes.
