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

Median wall-clock time on public Flutter projects, on a 4-vCPU Linux VM like a GitHub
Actions runner, with Flutter 3.50.1 and dartgo v0.4.0. In every run, dartgo printed the
same diagnostics and test results and exited with the same code as the stock command.

| Project | flutter test (first run) | dartgo test (first run) | flutter analyze (cold) | dartgo analyze | dart format | dartgo format |
| --- | --- | --- | --- | --- | --- | --- |
| [provider](https://github.com/rrousselGit/provider) | 19.1 s | **13.2 s** | 9.1 s | **3.1 s** | 0.13 s | hands off |
| [flutter_hooks](https://github.com/rrousselGit/flutter_hooks) | 24.3 s | **11.8 s** | 7.7 s | **2.7 s** | 0.08 s | hands off |
| [flutter_bloc](https://github.com/felangel/bloc) | 11.2 s | **8.5 s** | 4.9 s | **1.5 s** | 0.05 s | hands off |
| [go_router](https://github.com/flutter/packages/tree/main/packages/go_router) | 41.3 s | **21.7 s** | 8.5 s | **3.4 s** | 0.43 s | **0.16 s** |
| [wonderous](https://github.com/gskinnerTeam/flutter-wonderous-app) | no tests |  | 10.6 s | **3.7 s** | 0.30 s | **0.11 s** |
| [flutter/gallery](https://github.com/flutter/gallery) | 26.6 s* | **24.2 s*** | 14.7 s | **8.5 s** | 2.38 s | hands off |
| [lottie](https://github.com/xvrh/lottie-flutter) | **53.0 s** | 57.6 s | 13.0 s | **3.9 s** | 0.30 s | **0.12 s** |
| [flutter_svg](https://github.com/flutter/packages/tree/main/third_party/packages/flutter_svg) | 15.5 s | **11.8 s** | 6.1 s | **2.0 s** | 0.09 s | **0.02 s** |
| [flutter/samples](https://github.com/flutter/samples/tree/main/testing_app) testing_app | **12.2 s** | 12.5 s | 8.8 s | **2.5 s** | 0.05 s | **0.01 s** |

- **Test:** On the first run in a fresh checkout, which is what a CI job sees, dartgo is
  faster than `flutter test` on six of the eight projects with tests (1.1x to 2.1x). On
  lottie (0.92x) and testing_app (0.97x) the first run is not faster; each is one sample
  per tool, so treat the gap as noise. On later runs, when dartgo's compiled test programs
  are already cached, it is faster on all eight (1.2x to 4.6x; gallery: 23x). It needs
  0.6 to 1.0 GiB of memory on the first run.
- **Analyze:** 1.7x to 3.5x faster than a cold `flutter analyze` on all nine projects. Cold
  is what a CI job sees without a cached `~/.dartServer`. dartgo keeps no cache, so once the
  analysis server's cache is warm, as on a developer machine, `flutter analyze` is faster
  on go_router, wonderous, gallery and lottie. dartgo needs 1.5 to 3.8 GiB of memory here.
- **Format:** 2.5x to 5.0x faster on code in the current style. Code in the pre-3.7 short
  style is handed to `dart format`, which adds under 0.02 s on the small packages.
- Cold `flutter analyze` is one run per project.
- \* gallery's tests do not compile on Flutter 3.50.1, with stock `flutter test` either.
  Both tools report the same compile errors and results, and exit 1.

[docs/benchmarks.md](docs/benchmarks.md) has the method, all the measurements and how to
reproduce them.

## Install

dartgo runs on macOS and Linux (arm64 and x86-64). Windows is not supported yet.

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh
```

The script installs the latest release into `~/.local/bin`. Set `DARTGO_VERSION=v0.4.1`
to pin a release, or `DARTGO_BIN` to choose the directory. You can also download an
archive from [Releases](https://github.com/codenameakshay/dartgo/releases), or build it
from source with Go 1.27 or newer:

```sh
go install github.com/codenameakshay/dartgo/cmd/dartgo@latest
```

**Flutter version.** dartgo is a port of one SDK release and is checked against it:
**Dart 3.14.0, which Flutter 3.50.1 ships**. With another Dart SDK, `dartgo analyze`,
`dartgo format` and `dartgo test` hand every run to the stock commands, so they stay
correct but are no faster. For Flutter 3.47 (Dart 3.13.7), use dartgo v0.1.3. `dartgo version` prints the SDK version it supports.

## Use it in CI

### GitHub Actions

```yaml
steps:
  - uses: actions/checkout@v7
  - uses: subosito/flutter-action@v2
    with:
      flutter-version: 3.50.1
  - uses: codenameakshay/dartgo@v0.4.1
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
  - uses: codenameakshay/dartgo@main
    with:
      cache: true
  - run: flutter pub get
  - run: dartgo format --output=none --set-exit-if-changed .
  - run: dartgo analyze
  - run: dartgo test
```

- **Version:** the `cache` input is not yet in a tagged release (use `@main` until the
  next release). With an older release tag, GitHub warns about an unexpected input and
  nothing is cached.
- **What is cached:** dartgo's global cache directory (`~/.cache/dartgo` on Linux,
  `~/Library/Caches/dartgo` and `~/.cache/dartgo` on macOS, honoring `XDG_CACHE_HOME`
  set when the action runs) and per-package `**/.dart_tool/dartgo_test`. On current
  releases that covers compiled test harnesses (`test-cache/`), Impeller shaders
  (`shaders/`), and per-package test chunks; newer dartgo versions that store
  additional caches (such as format, analyze, seed, or opt-in test-result caches) in
  that directory are persisted automatically. Custom single-file cache overrides outside
  those paths are not cached.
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
  disables GitHub Actions caching). Note that if you enable an opt-in test-result cache
  in a dartgo version that stores results under the global cache directory, cached test
  results will be restored across CI runs matching the key.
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
  - uses: codenameakshay/dartgo@v0.4.1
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
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | DARTGO_VERSION=v0.4.1 sh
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

**When it hands off.** Each command hands a run to the stock command when it cannot
promise the same result. For example `flutter test --coverage`, new-style analyzer
plugins, code in the pre-3.7 formatting style, or a Dart SDK other than 3.14.0.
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
make dist VERSION=v0.4.1  # release archives in dist/
```

Pushing a `v*` tag builds the archives and publishes a GitHub release.

## License

BSD-3-Clause; see [LICENSE](LICENSE). dartgo contains code ported from the Dart SDK,
dart_style and Flutter. Their licenses are in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
