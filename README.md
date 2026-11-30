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
Actions runner, with Flutter 3.47.8. In every run, dartgo printed the same diagnostics and
test results and exited with the same code as the stock command.

| Project | flutter test (first run) | dartgo test (first run) | flutter analyze (cold) | dartgo analyze | dart format | dartgo format |
| --- | --- | --- | --- | --- | --- | --- |
| [localsend](https://github.com/localsend/localsend) app | 26.0 s | **20.5 s** | 15.7 s | **6.0 s** | 0.90 s | **0.39 s** |
| [provider](https://github.com/rrousselGit/provider) | 19.1 s | **17.4 s** | 10.1 s | **4.3 s** | 0.09 s | hands off |
| [flutter_hooks](https://github.com/rrousselGit/flutter_hooks) | 38.7 s | **32.3 s** | 13.3 s | **6.3 s** | 0.07 s | hands off |
| [go_router](https://github.com/flutter/packages/tree/main/packages/go_router) | 43.3 s | **31.5 s** | 14.6 s | hands off | 0.59 s | **0.25 s** |
| [flutter_bloc](https://github.com/felangel/bloc) | **11.7 s** | 14.4 s | 8.3 s | **5.7 s** | 0.04 s | hands off |
| [wonderous](https://github.com/gskinnerTeam/flutter-wonderous-app) | no tests | | 17.7 s | **6.6 s** | 0.31 s | **0.13 s** |
| [gitjournal](https://github.com/GitJournal/gitjournal) | 62.4 s* | 85.8 s* | 13.0 s | **5.9 s** | 0.30 s | hands off |
| [flutter/gallery](https://github.com/flutter/gallery) | 19.4 s* | 27.2 s* | 13.5 s | 12.4 s | 1.43 s | hands off |

- **Test:** on the first run in a fresh checkout, which is what a CI job sees, 0.8x to
  1.4x the speed of `flutter test` (flutter_bloc is slower). On later runs, when dartgo's
  compiled test programs are already in `.dart_tool`, 1.8x to 2.6x faster.
- **Analyze:** 1.1x to 2.7x faster than a cold `flutter analyze`, which is what a CI job
  sees without a cached `~/.dartServer`. dartgo keeps no cache, so once the analysis
  server's cache is fully warm, as on a developer machine, `flutter analyze` is faster
  than dartgo. dartgo also needs more memory: 2 to 4.2 GiB on these projects.
- **Format:** about 2.4x faster on code in the current style. Code in the pre-3.7 short
  style is handed to `dart format`, which costs about 0.03 s.
- \* These test suites do not compile on Flutter 3.47.8, with stock `flutter test` either.
  dartgo compiles once and then hands off, so it costs more.

[docs/benchmarks.md](docs/benchmarks.md) has the method, all the measurements and how to
reproduce them.

## Install

dartgo runs on macOS and Linux (arm64 and x86-64). Windows is not supported yet.

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | sh
```

The script installs the latest release into `~/.local/bin`. Set `DARTGO_VERSION=v0.1.3`
to pin a release, or `DARTGO_BIN` to choose the directory. You can also download an
archive from [Releases](https://github.com/codenameakshay/dartgo/releases), or build it
from source with Go 1.27 or newer:

```sh
go install github.com/codenameakshay/dartgo/cmd/dartgo@latest
```

**Flutter version.** dartgo is a port of one SDK release and is checked against it:
**Dart 3.13.7, which Flutter 3.47.8 and 3.47.9 ship**. With another Dart SDK,
`dartgo analyze` and `dartgo format` hand every run to the stock commands, so they stay
correct but are no faster. `dartgo version` prints the SDK version it supports.

## Use it in CI

### GitHub Actions

```yaml
steps:
  - uses: actions/checkout@v4
  - uses: subosito/flutter-action@v2
    with:
      flutter-version: 3.47.8
  - uses: codenameakshay/dartgo@v0.1.3
  - run: flutter pub get
  - run: dartgo format --output=none --set-exit-if-changed .
  - run: dartgo analyze
  - run: dartgo test
```

The action downloads the release for the runner's OS and architecture, checks its
checksum, and puts `dartgo` on `PATH`. Its `version` input picks a release (default
`latest`).

### Other CI systems

Install it with the script, then replace the commands:

```sh
curl -fsSL https://raw.githubusercontent.com/codenameakshay/dartgo/main/install.sh | DARTGO_VERSION=v0.1.3 sh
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
promise the same result. For example `flutter test --coverage`, a package that ships
`fix_data` YAML, code in the pre-3.7 formatting style, or a Dart SDK other than 3.13.7.
You see one line on stderr, such as:

```
dartgo analyze: handing off to flutter analyze: fix_data YAML is not ported yet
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
make dist VERSION=v0.1.3  # release archives in dist/
```

Pushing a `v*` tag builds the archives and publishes a GitHub release.

## License

BSD-3-Clause; see [LICENSE](LICENSE). dartgo contains code ported from the Dart SDK,
dart_style and Flutter. Their licenses are in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).
