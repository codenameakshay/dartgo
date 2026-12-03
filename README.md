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
Actions runner, with Flutter 3.50.1 and dartgo v0.3.0. In every run, dartgo printed the
same diagnostics and test results and exited with the same code as the stock command.

| Project | flutter test (first run) | dartgo test (first run) | flutter analyze (cold) | dartgo analyze | dart format | dartgo format |
| --- | --- | --- | --- | --- | --- | --- |
| [provider](https://github.com/rrousselGit/provider) | 26.2 s | **17.5 s** | 15.7 s | **7.1 s** | 0.21 s | hands off |
| [flutter_hooks](https://github.com/rrousselGit/flutter_hooks) | 39.9 s | **19.8 s** | 12.2 s | **6.8 s** | 0.20 s | hands off |
| [flutter_bloc](https://github.com/felangel/bloc) | 17.0 s | **12.2 s** | **7.2 s** | 7.9 s | 0.13 s | hands off |
| [go_router](https://github.com/flutter/packages/tree/main/packages/go_router) | 55.8 s | **35.0 s** | 13.2 s | **7.8 s** | 0.72 s | **0.33 s** |
| [wonderous](https://github.com/gskinnerTeam/flutter-wonderous-app) | no tests |  | 15.1 s | **9.0 s** | 0.57 s | **0.25 s** |
| [flutter/gallery](https://github.com/flutter/gallery) | 39.7 s* | **33.6 s*** | **23.0 s†** | 26.6 s | 3.43 s | hands off |
| [lottie](https://github.com/xvrh/lottie-flutter) | 80.9 s | **79.9 s** | 16.6 s | **9.0 s** | 0.50 s | **0.24 s** |
| [flutter_svg](https://github.com/flutter/packages/tree/main/third_party/packages/flutter_svg) | 20.9 s | **18.4 s** | 8.2 s | **4.6 s** | 0.16 s | **0.09 s** |
| [flutter/samples](https://github.com/flutter/samples/tree/main/testing_app) testing_app | 17.5 s | **16.6 s** | 11.5 s | **6.8 s** | 0.12 s | **0.05 s** |

- **Test:** dartgo is faster on every project with tests. On the first run in a fresh
  checkout, which is what a CI job sees, it is 1.01x to 2.0x faster than `flutter test`.
  On later runs, when dartgo's compiled test programs are already cached, it is 1.1x to
  4.8x faster (gallery: 21x). It needs 0.6 to 1.0 GiB of memory on the first run.
- **Analyze:** 1.7x to 2.2x faster than a cold `flutter analyze` on seven of the nine
  projects; flutter_bloc (0.91x) and gallery (0.86x) are slower. Cold is what a CI job sees
  without a cached `~/.dartServer`. dartgo keeps no cache, so once the analysis server's
  cache is warm, as on a developer machine, `flutter analyze` is faster on most of these
  projects. dartgo needs 1.3 to 4.1 GiB of memory here.
- **Format:** 1.8x to 2.4x faster on code in the current style. Code in the pre-3.7 short
  style is handed to `dart format`, which adds about 0.07 s on the small packages.
- † Cold `flutter analyze` is one run per project, except gallery: the median of five.
- \* gallery's tests do not compile on Flutter 3.50.1, with stock `flutter test` either.
  Both tools report the same compile errors and results, and exit 1.

[docs/benchmarks.md](docs/benchmarks.md) has the method, all the measurements and how to
reproduce them.

## Install

dartgo runs on macOS and Linux (arm64 and x86-64). Windows is not supported yet.

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh
```

The script installs the latest release into `~/.local/bin`. Set `DARTGO_VERSION=v0.4.0`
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
  - uses: actions/checkout@v4
  - uses: subosito/flutter-action@v2
    with:
      flutter-version: 3.50.1
  - uses: codenameakshay/dartgo@v0.4.0
  - run: flutter pub get
  - run: dartgo format --output=none --set-exit-if-changed .
  - run: dartgo analyze
  - run: dartgo test
```

The action downloads the release for the runner's OS and architecture, checks its
checksum, and puts `dartgo` on `PATH`. Its `version` input picks a release (default
`latest`).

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
  - uses: codenameakshay/dartgo@v0.4.0
    with:
      cache-build-runner: true
  - run: flutter pub get
  - run: dart run build_runner build
```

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
- **Saving:** the cache is saved only when the job succeeds.
- **More detail:** [docs/build_runner-cache.md](docs/build_runner-cache.md) has the
  measurements.

### Other CI systems

Install it with the script, then replace the commands:

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | DARTGO_VERSION=v0.4.0 sh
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
make dist VERSION=v0.4.0  # release archives in dist/
```

Pushing a `v*` tag builds the archives and publishes a GitHub release.

## License

BSD-3-Clause; see [LICENSE](LICENSE). dartgo contains code ported from the Dart SDK,
dart_style and Flutter. Their licenses are in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
