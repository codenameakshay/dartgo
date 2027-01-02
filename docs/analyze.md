# dartgo analyze

`dartgo analyze` is a drop-in replacement for `flutter analyze`. It runs a Go port of the
Dart analyzer (parser, element model, type inference, flow analysis, constant evaluation,
diagnostics and lint rules) and prints the same output, on the same streams, with the same
exit code as `flutter analyze`. Replace `flutter analyze` with `dartgo analyze` in scripts
and CI; the arguments do not change.

It supports Dart 3.11.0 to 3.14.5 (Flutter 3.41 to 3.50) and prints what the analyzer of your
SDK prints. See [Older SDKs](#older-sdks). With any other SDK it hands the run to
`flutter analyze`.

## Usage

```sh
dartgo analyze                      # the current package, as flutter analyze
dartgo analyze --no-pub --no-fatal-infos
dartgo analyze lib/src              # one file or directory in the package
```

| Option | Notes |
| --- | --- |
| `--pub`, `--no-pub` | Pub is on by default. When needed, dartgo runs `flutter pub get` inline before native analysis, matching `flutter analyze` (including pub workspaces and workspace globs). |
| `--fatal-infos`, `--fatal-warnings` (and `--no-` forms) | Same defaults as `flutter analyze`: both on. |
| `--congratulate`, `--preamble`, `--current-package` (and `--no-` forms) | |
| `--plugins`, `--no-plugins` | `--no-plugins` skips new-style analyzer plugins natively. |
| `--write <file>` | Writes diagnostics to `<file>` in addition to stdout/stderr. |
| `[paths...]` | One or more files or directories. |

Output on a terminal uses the same spinner, colors and line wrapping as `flutter analyze`.
Redirected output is byte for byte the same apart from the time in the last line.

## What it checks

- Every compile-time error and warning the analyzer reports, with `analysis_options.yaml`
  error processors (`errors:`), `exclude:`, `include:` chains, strict modes
  (`strict-casts`, `strict-inference`, `strict-raw-types`) and `// ignore:` comments.
- 252 of the SDK linter's 255 rules: all except three that only the Dart SDK's
  own packages use (`analyzer_element_model_tracking`, `analyzer_public_api`,
  `erase_dart_type_extension_types`). Removed rules get the analyzer's `removed_lint`
  warning.
- `pubspec.yaml`, `analysis_options.yaml`, and data-driven fix (`lib/fix_data.yaml` and
  `lib/fix_data/*.yaml`) diagnostics, as well as Flutter's manifest checks.

Each part is compared with the SDK's own analyzer on the analyzer's and linter's test
suites: about 9,000 diagnostic fixtures, the resolution and element fixtures, and every
lint rule's fixtures (see Checks below).

## When dartgo hands the run to `flutter analyze`

When dartgo cannot promise the same result, it runs the real `flutter analyze` with the
original arguments, prints one line on stderr, and exits with Flutter's exit code:

```
dartgo analyze: handing off to flutter analyze: lint rule analyzer_public_api is not ported
```

It hands off when:

- the Dart SDK is not one of 3.11.0 to 3.14.5;
- the SDK is older than Dart 3.14 and the code has a compile-time error after which that
  SDK can report something else than Dart 3.14 (see [Older SDKs](#older-sdks));
- `--plugins` or `--no-plugins` is used with a Flutter older than 3.50, which does not know it;
- `analysis_options.yaml` enables one of the three unported lint rules (the line names it),
  new-style analyzer `plugins:` (unless `--no-plugins` is passed), language experiments,
  or Chrome OS manifest checks;
- an option other than the ones above is used (`--watch`, `--machine`, `-v`,
  `--suggestions` and others);
- the manifest is unreadable or needs a check Flutter makes that is not ported;
- an explicit file target falls outside the native analysis scope (for example, excluded by
  `analysis_options.yaml`);
- an internal error stops the analysis.

Legacy analyzer plugins such as `custom_lint` do not cause a hand-off: `flutter analyze`
does not print their diagnostics either.

## Known differences

- The time in `(ran in Xs)` differs.
- Interrupting a run with Ctrl-C exits with a different code than Flutter.
- dartgo keeps the whole program in memory while it analyzes, so on a large app it uses
  more memory than the analysis server (see the numbers in the README). It runs the Go
  garbage collector less often than Go's default (`GOGC=400`) under a soft memory limit
  of 4,600 MiB, or 60% of the memory on Linux if that is less. The memory is the
  machine's RAM, or the lowest cgroup v1 or v2 limit on dartgo's cgroup and its
  parents. Set `GOGC` or `GOMEMLIMIT` to override either one. With `GOGC=off` and no
  `GOMEMLIMIT`, the soft limit still applies.

## Cache

Since v0.5.0, `dartgo analyze` keeps a cache in `analyze-v1` under `$XDG_CACHE_HOME/dartgo`
(by default `~/.cache/dartgo` on Linux and `~/Library/Caches/dartgo` on macOS). It
has two levels:

- **The whole run.** When no input changed, dartgo prints the stored diagnostics without
  analyzing anything. The key covers the dartgo build, the SDK, the paths to analyze and
  `--plugins`, the content of every analyzed file, the analysis options and their includes,
  the pubspec, the lock file, the package config and the files of path dependencies.
- **Each library.** When some files changed, dartgo analyzes only the libraries whose
  inputs changed and reuses the rest. What a library sees of the files it imports is their
  declarations: names, types, constants, initializers, annotations and doc comments. A
  comment or a function body can change without analyzing the importers again. (The
  exceptions are the bodies of mixins, and a method that starts or stops calling the
  method it overrides through `super`.) Hosted packages count in full. The SDK and the
  packages of the Flutter SDK count by its version files only: after you edit those
  packages, run with `DARTGO_NO_CACHE=1`.

**Unchanged repeats.** When a run is answered from the whole-run cache, dartgo also
records what it printed, its exit code, and the metadata (device, inode, size, mode, owner,
modification and change time) of every input. The next run with the same arguments,
directory and environment only compares that metadata and prints the record, before the
rest of dartgo is initialized. If anything differs, the run continues with the cache
above, which compares content. Runs on a terminal, runs with `--write`, inputs changed
within 20 ms of the run, projects with a symbolic link in an analyzed folder, and projects
on network, FUSE or overlay filesystems are not recorded. The records are in `stamp-v1`
under the same cache directory, at most 256 of them.

**Pub check.** Without `--no-pub`, Flutter starts Dart to ask pub whether the resolution is
current. That check compares the timestamps of a few files (the pubspecs, their
overrides, the lock file and the package config). dartgo runs it once and does not repeat
it while none of those files has changed. `dartgo test` does the same. In a workspace that
lists its members with a glob, a new folder can change the answer, so there dartgo asks pub
every time and records only runs with `--no-pub`.

The cache keeps at most 128 runs, 4,096 libraries and 128 MiB, and removes the oldest
entries first. Runs that hand off to `flutter analyze` are not cached; edits to
`analysis_options.yaml`, flags, or targets miss the cache so hand-off checks still run.

**Resident worker.** On a run that misses the whole-run cache, dartgo starts a background
worker (`dartgo _analyze-daemon`) that runs the analysis and keeps the linked SDK, the
Flutter framework and unchanged packages in memory. The next run after an edit, or a run
in another package of the same monorepo, asks the worker instead of starting from
nothing. The worker also keeps the files it read and the library graph, and checks with a
`stat` of each file and directory what changed since the last request. It reads a file
again when its size, inode, modification time or change time differ, or when it was
changed less than 20 ms before it was read, and always on a network file system. The
worker serves only processes of the same user, and it exits after 10 minutes without a
request. After 30 seconds without one it returns the memory it does not use to the
system. It exits within 30 seconds when no run can reach it any more, such as after
dartgo or the SDK was replaced, or when the cache folder was deleted. When a run leaves
its heap using more than 2,800 MiB, it collects garbage; if more than 1,800 MiB stays
live, it drops what it keeps and collects again; if more than 1,800 MiB is still live,
it answers the runs already waiting and exits, and the next run starts a new worker.

| Environment variable | Effect |
| --- | --- |
| `DARTGO_NO_CACHE=1` (or `true`) | Does not read or write the cache or the records, and does not use or start the worker. |
| `DARTGO_NO_DAEMON=1` (or `true`) | Does not use or start the worker; the cache is still used. Set it in CI when later steps need the memory. |
| `DARTGO_DAEMON_IDLE=<duration>` | How long the worker waits for a request before it exits, such as `15s` (default `10m`, minimum `100ms`). A worker that is already running keeps the value it started with. |
| `DARTGO_DAEMON_TIMEOUT=<duration>` | How long a client waits for the worker to reply, such as `2m` (default `5m` when unset or invalid). Set to `0` to disable the wait limit so clients wait their turn on the single worker. |

## Without Flutter

On a machine that has a Dart SDK and no Flutter (no `FLUTTER_ROOT`, and no `flutter` on
`PATH`), `dartgo analyze` stands in for `dart analyze`: the same output and exit codes, with
`--fatal-infos`, `--fatal-warnings`, `--no-fatal-warnings`, files and folders. It does not use the
caches or the worker. It hands the run to `dart analyze` for any other option, and when the code
has a compile-time error: `dart analyze` explains some errors with extra lines that dartgo does
not compute.

Known difference: under `strict-inference` on Dart 3.14, dartgo does not warn about a constructor
tear-off whose type arguments cannot be inferred.

## Older SDKs

dartgo is a port of Dart 3.14. Where the analyzer, the linter or `flutter analyze` of an older
supported release behaves differently, the code asks `internal/sdkver` for the SDK of the run.
Diagnostic texts, code names and the list of lint rules per release are in
`internal/diagnostic/older*.go` and `internal/project/options_lint_diagnostics.go`.

Most of what changed between releases is how the analyzer recovers from code that does not
compile. dartgo does not reproduce all of that. `internal/diagnostic/older_errors.go` lists the
548 errors that give the same diagnostics in every release. After any other error on an older
SDK, dartgo hands the run to `flutter analyze`. Code that compiles is not affected.

In a few rare cases, an older SDK reports an error in code that Dart 3.14 accepts, and dartgo
does not report it. Examples are `const .new(1).method()` before Dart 3.13, and an extension type that
inherits a method and a setter with the same name before Dart 3.12.

To compare with a release:

```sh
tool/older-sdk/setup.sh 3.12.2 ~/fvm/versions/3.44.4/bin/cache/dart-sdk   # once
tool/older-sdk/sweep.py all 3.12.2                                        # about a minute after the first run
```

## Supporting a new Dart patch release

dartgo accepts only the releases listed in `internal/formatcli/dart_style.pin`. To check a
new one, list what it changed in the sources dartgo ports:

```sh
gh api repos/dart-lang/sdk/compare/3.14.4...3.14.5 --jq '.files[].filename' |
  grep -E '^(DEPS|pkg/(analyzer|_fe_analyzer_shared|linter|analysis_server|front_end)/|sdk/lib/)'
gh api repos/flutter/flutter/compare/3.50.4...3.50.5 --jq '.files[].filename' |
  grep -E '^(DEPS|pubspec\.lock|packages/flutter_tools/pubspec\.yaml|packages/(flutter_tools|flutter_test)/lib/)'
```

The API lists at most 300 files, so compare a larger release in a checkout. If nothing in
the output changes what the commands print, move the old `dart_sdk` value to
`dart_sdk_same`, set the new `dart_sdk`, and run `tool/ci-dropin.sh` with that Flutter.
Releases of an older minor version go to `dart_sdk_older`, after the dart_style version they ship.

## Checks

```sh
tool/dev-setup.sh                  # reference SDK checkout and the oracle (once)
tool/diags-sweep.sh                # every diagnostic fixture against the analyzer
tool/lint-sweep.sh <rule-list>     # lint rule fixtures against the linter
tool/yamldiags-gate.sh             # pubspec and analysis options diagnostics
tool/resolved-gate.sh              # resolved AST against the analyzer
tool/elements-gate.sh              # element model against the analyzer
tool/ci-dropin.sh [package]        # dartgo against flutter analyze, dart format, flutter test
```
