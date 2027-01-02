# dartgo

dartgo is a faster drop-in replacement for `flutter test`, `flutter analyze` and
`dart format`, written in Go.

```sh
dartgo test       # instead of flutter test
dartgo analyze    # instead of flutter analyze
dartgo format .   # instead of dart format .
```

Each command takes the same arguments as the command it replaces, and prints the same
output with the same exit code. When it meets something it does not support yet, it prints
one line on stderr and runs the stock command instead. The aim is that switching CI to
dartgo changes how long it takes, not what it reports. Each command's page lists the
known differences.

## Numbers

Wall-clock time on public Flutter projects, on a 4-core Linux arm64 machine, with
Flutter 3.50.1 and dartgo v0.6.0. In all 222 runs that were compared, dartgo exited with the
same code and printed the same diagnostics as the stock command. Test results matched on
seven of the eight projects with tests; on gallery, stock added one timing-dependent
error record (see the footnote). `analyze` and `test` ran with `--no-pub`.

**On your machine.** The next run after adding a comment line to the largest file in `lib/`,
and the next run when nothing changed:

| Project | flutter analyze after an edit | dartgo analyze after an edit | dartgo analyze, nothing changed | dartgo format, nothing changed |
| --- | --- | --- | --- | --- |
| provider | 2.4 s | **108 ms** | **7 ms** | **4 ms** |
| flutter_hooks | 2.2 s | **58 ms** | **7 ms** | **4 ms** |
| flutter_bloc | 1.8 s | **37 ms** | **7 ms** | **4 ms** |
| go_router | 2.5 s | **107 ms** | **7 ms** | **4 ms** |
| wonderous | 2.7 s | **66 ms** | **11 ms** | **5 ms** |
| gallery | 5.9 s | **5.2 s** | **73 ms** | **5 ms** |
| lottie | 2.7 s | **148 ms** | **7 ms** | **5 ms** |
| flutter_svg | 2.1 s | **56 ms** | **7 ms** | **4 ms** |
| samples | 2.4 s | **33 ms** | **6 ms** | **4 ms** |

- **After an edit,** dartgo analyzes the edited file and what the edit can affect. A comment
  or a function body does not affect the files that import it; a changed declaration does,
  so such an edit takes longer ([docs/analyze.md](docs/analyze.md#cache)). In a small file,
  an edit takes 24 to 77 ms on these projects. gallery's largest file is 50,527 lines of
  generated code, so dartgo gains little there; an edit in a small file of gallery takes
  75 ms, against 2.8 s.
- **The worker:** the times after an edit need dartgo's background worker, which stays for 10
  minutes after the last run. The first edit after that takes seconds again, because it has to
  load the Dart SDK and Flutter.
- **Nothing changed:** a warm `flutter analyze` takes 1.7 to 2.6 s on these projects. The
  `dartgo analyze` times are for output on a terminal; on gallery, most of the time goes to
  printing 687 diagnostics. When the output goes to a file or a pipe, it takes 4 to 7 ms on all
  nine projects.

**In CI, with nothing cached.** The first test run in a fresh checkout, and `analyze` and
`format` without a cache:

| Project | flutter test | dartgo test | flutter analyze (cold) | dartgo analyze | dart format | dartgo format |
| --- | --- | --- | --- | --- | --- | --- |
| [provider](https://github.com/rrousselGit/provider) | 32.0 s | **23.9 s** | 17.7 s | **3.4 s** | 0.20 s | **0.03 s** |
| [flutter_hooks](https://github.com/rrousselGit/flutter_hooks) | 47.7 s | **24.6 s** | 14.6 s | **3.5 s** | 0.20 s | **0.03 s** |
| [flutter_bloc](https://github.com/felangel/bloc) | 20.7 s | **15.0 s** | 9.2 s | **2.4 s** | 0.11 s | **0.01 s** |
| [go_router](https://github.com/flutter/packages/tree/main/packages/go_router) | 66.8 s | **39.5 s** | 16.8 s | **3.9 s** | 0.89 s | **0.27 s** |
| [wonderous](https://github.com/gskinnerTeam/flutter-wonderous-app) | no tests |  | 19.6 s | **4.3 s** | 0.62 s | **0.15 s** |
| [flutter/gallery](https://github.com/flutter/gallery) | **36.7 s**\* | 45.9 s\* | 28.2 s | **10.1 s** | 4.10 s | **0.84 s** |
| [lottie](https://github.com/xvrh/lottie-flutter) | 104.1 s | **95.3 s** | 19.6 s | **4.4 s** | 0.59 s | **0.17 s** |
| [flutter_svg](https://github.com/flutter/packages/tree/main/third_party/packages/flutter_svg) | 26.1 s | **22.2 s** | 10.7 s | **2.3 s** | 0.14 s | **0.03 s** |
| [flutter/samples](https://github.com/flutter/samples/tree/main/testing_app) testing_app | 21.7 s | **20.4 s** | 14.4 s | **3.1 s** | 0.10 s | **0.01 s** |

- **Test:** dartgo is faster than `flutter test` on seven of the eight projects with tests
  (1.06x to 1.9x), and slower on gallery (0.80x); each first run is one sample per tool. On
  later runs, when dartgo's compiled test programs are cached, it is faster on all eight
  (1.09x to 4.3x). It needs 0.7 to 1.1 GiB of memory on the first run.
- **Analyze:** 2.8x to 5.3x faster than a cold `flutter analyze`, which is what a CI job
  sees without a cached `~/.dartServer`; that is one run per project. Without its own cache,
  dartgo is slower than a warm `flutter analyze`, and needs 1.1 to 3.7 GiB of memory. With
  the action's [`cache: true`](#use-it-in-ci), an unchanged project is not analyzed again.
  dartgo then compares file contents and, without `--no-pub`, starts Dart to ask pub
  whether the packages are current. That was not timed in CI.
- **Format:** about 3.3x faster or more on all nine projects. dartgo formats both of
  dart_style's styles itself: the current one, and the older one for code below language
  version 3.7.
- \* gallery's tests do not compile on Flutter 3.50.1, with stock `flutter test` either.
  Both tools report the same compile errors and exit 1. In this run, stock also attached
  an extra "compiler exited" error to a test file that compiled and passed; it depends on
  timing, and dartgo does not add it ([docs/test.md](docs/test.md#known-differences-from-stock)).

[docs/benchmarks.md](docs/benchmarks.md) has the method, all the measurements and how to
reproduce them.

## Install

dartgo runs on macOS, Linux and Windows (arm64 and x86-64).

On macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh
```

The script installs the latest release into `~/.local/bin`. Set `DARTGO_VERSION=v0.8.3`
to pin a release, or `DARTGO_BIN` to choose the directory.

On Windows, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.ps1 | iex
```

That script installs into `%LOCALAPPDATA%\Programs\dartgo` and adds the folder to your
`PATH`. It reads the same two variables. Two speedups are not on Windows yet: the worker that
keeps a project in memory between runs, and `dartgo test --dartgo-result-cache`.

You can also download an
archive from [Releases](https://github.com/codenameakshay/dartgo/releases), or build it
from source with Go 1.27 or newer:

```sh
go install github.com/codenameakshay/dartgo/cmd/dartgo@latest
```

**Flutter version.** dartgo supports these stable releases:

| Flutter | Dart |
| --- | --- |
| 3.50.0 to 3.50.4 | 3.14.0 to 3.14.5 |
| 3.47.0 to 3.47.9 | 3.13.0 to 3.13.7 |
| 3.44.0 to 3.44.9 | 3.12.0 to 3.12.2 |
| 3.41.0 to 3.41.9 | 3.11.0 to 3.11.6 |

It is a port of Dart 3.14.4 that also knows what the analyzer, linter, formatter and
`flutter test` of the older releases did differently. It reads the version of your SDK and
prints what that SDK prints; there is nothing to configure. With any other Dart SDK, every
command hands the run to the stock command, so it stays correct but is no faster.
`dartgo test` also does that on Flutter 3.41.0.
`dartgo version` prints the range it supports.

**Dart without Flutter.** On a machine that has a Dart SDK and no Flutter, `dartgo format` works
the same, `dartgo analyze` prints what `dart analyze` prints, and `dartgo test` runs
`dart test`. The Dart SDK must be one of the versions above, or the run goes to the stock command.

## Use it in CI

### GitHub Actions

```yaml
steps:
  - uses: actions/checkout@v7
  - uses: subosito/flutter-action@v2
    with:
      flutter-version: 3.50.4
  - uses: codenameakshay/dartgo@v0.8.3
  - run: flutter pub get
  - run: dartgo format --output=none --set-exit-if-changed .
  - run: dartgo analyze
  - run: dartgo test
```

The action downloads the release for the runner's OS and architecture, checks its
checksum, and puts `dartgo` on `PATH`. Its `version` input picks a release (default
`latest`).

**Runner version.** The action runs `actions/cache@v6`, which needs Node 24 and so
Actions runner 2.327.1 or newer. GitHub-hosted runners have it. The runner loads that
step when the job starts, even with `cache` and `cache-build-runner` off, so update older
self-hosted runners first.

**Caching dartgo.** Set `cache: true` to persist dartgo's caches between CI runs:

```yaml
  - uses: codenameakshay/dartgo@v0.8.3
    with:
      cache: true
  - run: flutter pub get
  - run: dartgo format --output=none --set-exit-if-changed .
  - run: dartgo analyze
  - run: dartgo test
```

- **Version:** the `cache` input is new in v0.5.0. With an older release, GitHub warns
  about an unexpected input and nothing is cached.
- **What is cached:** dartgo's global cache directory (`~/.cache/dartgo` on Linux,
  `~/Library/Caches/dartgo` and `~/.cache/dartgo` on macOS, honoring `XDG_CACHE_HOME`
  set when the action runs) and per-package `**/.dart_tool/dartgo_test`. That covers
  the format and analyze caches, the compiled test harness and Flutter framework seeds,
  Impeller shaders, per-package test chunks, and the opt-in test-result cache. A
  `DARTGO_FORMAT_CACHE` file outside those paths is not cached.
- **Order:** set up Flutter before this step so the Dart/Flutter SDK version is
  included in the cache key. If `dart` is not on `PATH` yet, the action still works, and
  dartgo's own cache keys still guard against SDK mismatches.
- **Cache key:** the runner's OS and architecture, the installed `dartgo` version, the
  Dart/Flutter SDK version, the job's id, `pubspec.lock`/`pubspec.yaml`, and your
  Dart/config files. When only source files change, `restore-keys` falls back to the
  job's previous cache so matching entries are reused, and saves the refreshed cache
  when the job succeeds.
- **Correctness and opt-out:** dartgo validates its own cache keys, file
  metadata/hashes, and SDK/version stamps on read (leaving `cache: false`, the default,
  disables GitHub Actions caching). If you turn on the opt-in test-result cache
  (`--dartgo-result-cache`), cached test results are restored across CI runs that
  match the key.
- **Saving and isolation:** the cache is saved only when the job succeeds. GitHub
  Actions scopes caches by ref, so pull requests (including from forks) can restore
  caches from the base or default branch while any cache they save stays isolated to the
  pull request's ref and cannot affect the base branch.

**build_runner.** If your job runs `dart run build_runner build`, set
`cache-build-runner: true`. Most of a fresh build_runner run goes to compiling its build
script, not to generating code. With this input, the action caches the compiled script
between runs, and build_runner reuses it when nothing it depends on has changed. The
numbers were measured with build_runner 2.16 and 2.17. Releases before 2.9 ignore the
cache and compile as before:

| Project | First run | With the cache |
| --- | --- | --- |
| [pana](https://github.com/dart-lang/pana) (json_serializable) | 22.9 s | **4.3 s** |
| [lichess](https://github.com/lichess-org/mobile) (freezed, json_serializable) | 36.8 s | **16.4 s** |

```yaml
  - uses: codenameakshay/dartgo@v0.8.3
    with:
      cache-build-runner: true
  - run: flutter pub get
  - run: dart run build_runner build
```

- **Version:** the input is new in v0.4.1. With an older release, GitHub warns about an
  unexpected input and nothing is cached.
- **Order:** set up Flutter before this step.
- **Cache key:** the runner's OS and architecture, the Dart SDK, the workspace path,
  the job's id and your `pubspec.lock` files. Each job keeps its own cache, and a job
  with no cache of its own starts from another job's.
- **Out-of-date cache:** when dependencies change, the cache is out of date.
  build_runner notices and compiles again, so the output is still correct.
- **No committed `pubspec.lock`:** run `flutter pub get` before this step, so the key
  uses the lock it resolves. Otherwise the key never changes, and an exact hit is never
  saved again. After dependencies change, every run compiles again.
- **Path dependencies:** when only a builder's source in a path dependency changes,
  the lock and the key stay the same. Every run compiles until the lock changes. The
  output is still correct.
- **Saving:** the cache is saved only when the job succeeds. Runs with read-only cache
  access, such as pull requests from forks, restore it but may not save.
- **More detail:** [docs/build_runner-cache.md](docs/build_runner-cache.md) has the
  measurements.

### Other CI systems

Install it with the script, then replace the commands:

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | DARTGO_VERSION=v0.8.3 sh
export PATH="$HOME/.local/bin:$PATH"
dartgo analyze
```

## The commands

| Command | Replaces | Details |
| --- | --- | --- |
| `dartgo test [args]` | `flutter test` | [docs/test.md](docs/test.md) |
| `dartgo analyze [args]` | `flutter analyze` | [docs/analyze.md](docs/analyze.md) |
| `dartgo format [args]` | `dart format` | [docs/format.md](docs/format.md) |

**Why it is faster.**

- `dartgo test` compiles your test files together into a few programs, and runs them in
  `-j` long-lived `flutter_tester` processes. `flutter test` compiles each test file and
  starts a new engine for it.
- `dartgo analyze` analyzes the libraries of your package in parallel, in a single native
  process, with no analysis server to start.
- `dartgo format` formats files on all cores.
- `dartgo format` and `dartgo analyze` keep content-addressed caches on disk, so a file
  or library whose inputs did not change is not formatted or analyzed again. When nothing
  at all changed, dartgo prints the last run's output again.
- `dartgo analyze` leaves a background worker that keeps the Dart SDK, Flutter and your
  packages loaded for the next run. It exits after 10 minutes without one, and held 1.2 to
  1.6 GB while idle on three of these projects, measured on a 16-core x86-64 machine.
  `DARTGO_NO_DAEMON=1` turns it off, for example in CI jobs that are short of memory.
- `DARTGO_NO_CACHE=1` turns off the worker and the format, analyze, test compiler and
  test-result caches. The caches of test assets, shaders and test timings stay on.

**When it hands off.** Each command hands a run to the stock command when it cannot
promise the same result. For example `flutter test --coverage`, new-style analyzer
plugins, or a Dart SDK outside 3.11.0 to 3.14.5.
You see one line on stderr, such as:

```
dartgo test: handing the run to flutter test: unsupported option --coverage
```

The run then behaves exactly as the stock command, with its output and exit code. The
command pages list every hand-off case and every known difference.

Rules of your own that run with `custom_lint` can run in dartgo too, written in Go:
[docs/customlint.md](docs/customlint.md).

## How it is checked

dartgo is a port, not a reimplementation. The scanner, parser, analyzer, linter and
formatter follow the Dart SDK and dart_style sources, and every part is compared with the
original:

- the formatter, on the 5,410 dart_style test fixtures of both styles and on real projects,
  byte for byte;
- the analyzer, on more than 9,000 diagnostic fixtures and the resolution and element
  tests extracted from the SDK, plus every ported lint rule's tests;
- the older SDKs, by running dartgo and each SDK's own analyzer on about 19,000 fixtures per
  release: this repo's and the ones in that SDK's own tests (`tool/older-sdk`);
- the commands, by running them next to the stock commands on real Flutter projects:
  stdout, stderr and exit code (`tool/ci-dropin.sh`).

## Development

```sh
go build ./cmd/dartgo     # or: make build, make install
go test ./cmd/... ./internal/...
tool/dev-setup.sh         # the reference Dart SDK and dart_style checkouts for the
                          # oracle, the generators and the gate scripts
make dist VERSION=v0.8.3  # release archives in dist/
```

Pushing a `v*` tag builds the archives and publishes a GitHub release.

## License

BSD-3-Clause; see [LICENSE](LICENSE). dartgo contains code ported from the Dart SDK,
dart_style and Flutter. Their licenses are in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
