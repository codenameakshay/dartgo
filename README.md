# dartgo

dartgo is a Go rewrite of the Dart toolchain, built one command at a time.
Today it ships these commands:

- `dartgo test`: a drop-in for `flutter test`. It gives the same results and
  exit codes, in about a quarter of the time on a large suite.
- `dartgo format`, `dartgo project`, and the parser, token and AST dump
  commands that test them.

This file covers `dartgo test`.

## Install

From a checkout, with Go installed:

```sh
go install ./cmd/dartgo
```

or build a release binary and put it in `$GOBIN`, or in `~/bin` when `GOBIN` is not set:

```sh
make install
```

`dartgo test` needs a Flutter SDK. It uses `FLUTTER_ROOT`, or the `flutter` on `PATH`.

## Use

Run it where you would run `flutter test`, from a package root:

```sh
dartgo test                                  # every *_test.dart under test/
dartgo test test/models test/app_test.dart   # files and directories
dartgo test --no-pub -j 8 --exclude-tags golden
dartgo test --name 'cart' --file-reporter json:build/results.json
```

Why it is fast: it compiles every test file once, then runs disjoint subsets of
the files in `-j` `flutter_tester` processes. Stock `flutter test` starts one
engine per file.

### Flags

These flags have the names, abbreviations and defaults of `flutter test`.

| Flag | Notes |
| --- | --- |
| `paths...` | Test files and directories, relative to the package. |
| `--name`, `--plain-name` | Repeatable. Passed to package:test in every tester. |
| `-t, --tags`, `-x, --exclude-tags` | Passed to package:test, so `dart_test.yaml` tag definitions and boolean selectors work as they do in stock. |
| `-j, --concurrency` | Number of tester processes, each running one test file at a time, so `-j N` runs N files at once as stock does. Default: half the cores. |
| `--update-goldens` | |
| `--fail-fast` | The first failure stops every tester. Which tests had run by then can differ from stock. |
| `--run-skipped` | |
| `--timeout`, `--ignore-timeouts` | |
| `--test-randomize-ordering-seed` | A number, or `random` (dartgo picks one and prints it). |
| `-r, --reporter` | `json` prints one merged JSON event stream. `silent` prints nothing. `compact`, `expanded` and `failures-only` all print dartgo's own summary. |
| `--file-reporter json:<path>` | Writes the same merged JSON event stream to a file. |
| `-D, --dart-define`, `--dart-define-from-file` | A `.json` file with string, bool and integer values. |
| `--pub`, `--no-pub` | With pub on, `flutter pub get` runs first when flutter itself would run it: the lockfile or package config is missing or older than the pubspec, or the Flutter version changed. |
| `--test-assets`, `--no-test-assets` | |
| `-v, --verbose` | Prints setup details. |

`dartgo test-normalize EVENTS.jsonl` prints the sorted `file`, `name`, `result`, `skipped` lines of a package:test JSON
events file, which is how the gate scripts compare two runs.

### Test assets and native assets

dartgo needs `build/unit_test_assets`. When it is missing or stale (the
pubspec, lockfile, package config, an asset, font or shader file, a native
asset hook input, or the Flutter build changed), dartgo has `flutter test`
build it by running `flutter test --no-pub` on an empty test file. The bundle
is made by flutter's own code, so it is the directory a stock run makes, and
the same step builds the native assets that hooks produce, such as `sqlite3`.
That costs a few seconds, only when something changed.

## The hand-off rule

A hand-off is always correct. A guess is not. When dartgo cannot do something
faithfully, it runs the real `flutter test` with your original arguments,
prints one line to stderr that says so, and returns flutter's exit code.

```
dartgo test: handing the run to flutter test: unsupported option --coverage
```

It hands off for:

- any option it does not reproduce: `--coverage`, `--start-paused`, `--platform`, `--machine`,
  devices, `--flavor`, sharding, `-h`, and anything unknown;
- `--reporter github`, `--file-reporter` with a reporter other than `json`, an `.env` file for
  `--dart-define-from-file`, a test path with a query string;
- integration tests (`integration_test/`);
- a `dart_test.yaml` that sets `platforms`, `define_platforms`, `override_platforms`, `reporter`,
  `file_reporters` or `include`;
- a run outside a package root, or with no `.dart_tool/package_config.json`;
- a default run in a package with no `test/` directory or no test files;
- a compile error in the combined entrypoint, so flutter reports it file by file as it always does;
- `--no-test-assets` in a package whose dependencies build native assets;
- a failed `flutter pub get`, an incomplete Flutter SDK, or a test asset build that did not finish.

## Known differences from stock

- Isolation between files is weaker. Files in one tester process share a
  process, and so share process-global state such as static variables, the
  environment and the working directory. The Dart isolate and the engine
  are still separate per file. Files that register fonts (`FontLoader`,
  `loadFontFromList`, directly or through a same-package import) run one per
  process, because the font registry is process-wide.
- Each tester process runs at most 20 files, then a fresh one takes the next 20. This keeps the memory of a tester from growing across hundreds of files. Every tester still loads the one compiled program for the whole run (about 230 MB for 582 files).
- A tester that crashes or hangs is killed after 2 minutes without events,
  and its unfinished files rerun one per process. A rerun that reports a
  failure keeps it. Same-name tests at one source location that swap places on
  a rerun keep one row with the diagnostics of both attempts.
- An explicitly named directory with no tests, and no other path, exits 79
  without running anything. Stock runs the whole `test/` directory in that case.
- Output for humans is dartgo's own summary, not package:test's compact or
  expanded reporter. `print` output appears only for failing tests, and in the
  JSON stream.
- `--fail-fast` and `--reporter json` report whole files: a file that a killed
  or crashed tester did not finish leaves no partial events in the JSON stream.
- `flutter test` generates a Dart plugin registrant but its tester never runs
  it; dartgo does not generate one either.
- `--name` and the other filters are applied by package:test inside each tester, so a regular expression
  is a Dart regular expression, as in stock.
- Unlike `flutter test`, there is no `-N` abbreviation for `--name`; flutter 3.47 has none either.

## Gates

```sh
tool/testrunner-gate.sh <package> [flutter test arguments...]   # compare with stock, 3 runs
tool/testrunner-regressions.sh <prepared package>               # small real-tester cases
tool/measure.sh <file> -- <command>                             # wall, CPU and peak memory
go vet ./... && go test -race ./... && test -z "$(gofmt -l .)"
```
