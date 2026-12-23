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

Median wall-clock time on public Flutter projects, on a 4-core Linux arm64 machine, with
Flutter 3.50.1 and dartgo v0.5.0. In every run, dartgo exited with the same code and
printed the same diagnostics as the stock command. Test results matched on
seven of the eight projects with tests; on gallery, stock added one timing-dependent
error record (see the footnote).

"No cache" is a CI job without a restored dartgo cache. "Cached" is the next run on an
unchanged project, on a developer machine or in CI with the action's `cache: true`.

| Project | flutter test (first run) | dartgo test (first run) | flutter analyze (cold) | dartgo analyze (no cache) | dartgo analyze (cached) | dart format | dartgo format (no cache) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [provider](https://github.com/rrousselGit/provider) | 32.3 s | **23.0 s** | 16.2 s | **3.8 s** | **≤0.01 s** | 0.21 s | hands off |
| [flutter_hooks](https://github.com/rrousselGit/flutter_hooks) | 48.6 s | **24.5 s** | 14.6 s | **3.4 s** | **≤0.01 s** | 0.20 s | hands off |
| [flutter_bloc](https://github.com/felangel/bloc) | 11.4 s | **10.7 s** | 9.4 s | **2.2 s** | **≤0.01 s** | 0.12 s | hands off |
| [go_router](https://github.com/flutter/packages/tree/main/packages/go_router) | 67.9 s | **39.2 s** | 16.2 s | **4.3 s** | **≤0.01 s** | 0.92 s | **0.27 s** |
| [wonderous](https://github.com/gskinnerTeam/flutter-wonderous-app) | no tests |  | 19.2 s | **5.4 s** | **≤0.01 s** | 0.69 s | **0.16 s** |
| [flutter/gallery](https://github.com/flutter/gallery) | **36.9 s*** | 42.7 s* | 27.9 s | **10.7 s** | **≤0.01 s** | 4.09 s | hands off |
| [lottie](https://github.com/xvrh/lottie-flutter) | 102.2 s | **95.8 s** | 19.5 s | **5.3 s** | **≤0.01 s** | 0.59 s | **0.17 s** |
| [flutter_svg](https://github.com/flutter/packages/tree/main/third_party/packages/flutter_svg) | 27.1 s | **24.8 s** | 10.3 s | **2.6 s** | **≤0.01 s** | 0.14 s | **0.03 s** |
| [flutter/samples](https://github.com/flutter/samples/tree/main/testing_app) testing_app | **21.8 s** | 22.1 s | 14.6 s | **3.6 s** | **≤0.01 s** | 0.10 s | **0.01 s** |

- **Test:** On the first run in a fresh checkout, which is what a CI job sees, dartgo is
  faster than `flutter test` on six of the eight projects with tests (1.07x to 2.0x).
  testing_app (0.99x) is even, and gallery (0.86x) is slower; each first run is one
  sample per tool. On later runs, when dartgo's compiled test programs are cached, it is
  faster on all eight (1.06x to 4.1x). It needs 0.4 to 1.1 GiB of memory on the first
  run.
- **Analyze:** with no cache, 2.6x to 4.3x faster than a cold `flutter analyze` on all
  nine projects. Cold is what a CI job sees without a cached `~/.dartServer`. With no
  cache, dartgo is slower than a warm `flutter analyze` (1.7 to 2.6 s here). Its own
  cache answers an unchanged project in 10 ms or less, with about 20 MiB of memory;
  without it, dartgo needs 1.1 to 3.6 GiB. After an edit, dartgo analyzes only the
  libraries whose inputs changed ([docs/analyze.md](docs/analyze.md#cache)).
- **Format:** 3.4x to 4.7x faster on code in the current style with no cache (samples:
  0.10 s against 0.01 s), and 10 ms or less on an unchanged project with the cache. Code
  in the pre-3.7 short style is handed to `dart format`, which adds under 0.02 s on the
  small packages.
- Cold `flutter analyze` and each first test run are one run per project.
- \* gallery's tests do not compile on Flutter 3.50.1, with stock `flutter test` either.
  Both tools report the same compile errors and exit 1. In this run, stock also attached
  an extra "compiler exited" error to a test file that compiled and passed; it depends on
  timing, and dartgo does not add it ([docs/test.md](docs/test.md#known-differences-from-stock)).

[docs/benchmarks.md](docs/benchmarks.md) has the method, all the measurements and how to
reproduce them.

## Install

dartgo runs on macOS and Linux (arm64 and x86-64). Windows is not supported yet.

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh
```

The script installs the latest release into `~/.local/bin`. Set `DARTGO_VERSION=v0.5.3`
to pin a release, or `DARTGO_BIN` to choose the directory. You can also download an
archive from [Releases](https://github.com/codenameakshay/dartgo/releases), or build it
from source with Go 1.27 or newer:

```sh
go install github.com/codenameakshay/dartgo/cmd/dartgo@latest
```

**Flutter version.** dartgo is a port of one SDK release and is checked against it:
**Dart 3.14.4, which Flutter 3.50.4 ships**. Dart 3.14.0 to 3.14.3 (Flutter 3.50.0 to
3.50.3) have the same analyzer, linter and formatter, so they are supported too. With
another Dart SDK, `dartgo analyze`,
`dartgo format` and `dartgo test` hand every run to the stock commands, so they stay
correct but are no faster. For Flutter 3.47 (Dart 3.13.7), use dartgo v0.1.3. `dartgo version` prints the SDK versions it supports.

## Use it in CI

### GitHub Actions

```yaml
steps:
  - uses: actions/checkout@v7
  - uses: subosito/flutter-action@v2
    with:
      flutter-version: 3.50.4
  - uses: codenameakshay/dartgo@v0.5.3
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
  - uses: codenameakshay/dartgo@v0.5.3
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
  - uses: codenameakshay/dartgo@v0.5.3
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
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | DARTGO_VERSION=v0.5.3 sh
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
  or library whose inputs did not change is not formatted or analyzed again. Set
  `DARTGO_NO_CACHE=1` to turn off dartgo's format, analyze (and its worker), test
  compiler and test-result caches.

**When it hands off.** Each command hands a run to the stock command when it cannot
promise the same result. For example `flutter test --coverage`, new-style analyzer
plugins, code in the pre-3.7 formatting style, or a Dart SDK other than 3.14.0 to
3.14.4.
You see one line on stderr, such as:

```
dartgo test: handing the run to flutter test: unsupported option --coverage
```

The run then behaves exactly as the stock command, with its output and exit code. The
command pages list every hand-off case and every known difference.

## How it is checked

dartgo is a port, not a reimplementation. The scanner, parser, analyzer, linter and
formatter follow the Dart SDK and dart_style sources, and every part is compared with the
original:

- the formatter, on the 3,177 dart_style test fixtures and on real projects, byte for byte;
- the analyzer, on more than 9,000 diagnostic fixtures and the resolution and element
  tests extracted from the SDK, plus every ported lint rule's tests;
- the commands, by running them next to the stock commands on real Flutter projects:
  stdout, stderr and exit code (`tool/ci-dropin.sh`).

## Development

```sh
go build ./cmd/dartgo     # or: make build, make install
go test ./cmd/... ./internal/...
tool/dev-setup.sh         # the reference Dart SDK and dart_style checkouts for the
                          # oracle, the generators and the gate scripts
make dist VERSION=v0.5.3  # release archives in dist/
```

Pushing a `v*` tag builds the archives and publishes a GitHub release.

## License

BSD-3-Clause; see [LICENSE](LICENSE). dartgo contains code ported from the Dart SDK,
dart_style and Flutter. Their licenses are in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
