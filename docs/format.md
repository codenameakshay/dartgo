# dartgo format

`dartgo format` is a drop-in replacement for `dart format`. It formats Dart source with a
Go port of dart_style and prints the same text, in the same order, with the same exit
codes as the real command. Replace `dart format` with `dartgo format` in scripts and CI;
the arguments do not change.

Pinned releases (`internal/formatcli/dart_style.pin`, read by `dartgo format --version`
and by the `tool/` scripts):

| Formatter | Shipped with |
| --- | --- |
| dart_style 3.1.14 | Dart 3.14.0 to 3.14.5 (Flutter 3.50) |
| dart_style 3.1.13 | Dart 3.13.2 to 3.13.7 (Flutter 3.47.2 to 3.47.9) |
| dart_style 3.1.10 | Dart 3.13.0 and 3.13.1 (Flutter 3.47.0 and 3.47.1) |
| dart_style 3.1.6 | Dart 3.12.0 to 3.12.2 (Flutter 3.44) |
| dart_style 3.1.4 | Dart 3.11.0 to 3.11.6 (Flutter 3.41) |

dartgo is a port of 3.1.14 and formats as the dart_style of your SDK does. The fixtures of all
five releases pass.

The upstream pin is `5a9534fad9ff2faba89596a70323d2b1f1bcf163`. Compared with
3.1.13, it only changes disabled profiling instrumentation, the version string,
and a test-only URI-to-path conversion; no formatting rules or tall fixtures change.
The pinned formatter still declares 3.13 as its latest language version, including
in `--version --verbose`. Keep that default and fixture version history for parity;
explicit 3.14 language versions are covered by the CLI parity checks. The SDK
handoff guard reads the Dart SDK versions in the pin, not the formatter's language-version history.

## Usage

```
dartgo format [options...] <files or directories...>
dartgo format [options...] < source.dart
```

Every option of `dart format` is supported with the same meaning, defaults and error
messages. `dartgo format --help` and `--help --verbose` print the text of `dart format`.

| Option | Notes |
| --- | --- |
| `-o, --output=write\|show\|json\|none` | `write` is the default for paths, `show` for stdin. `json` prints one object per file: `path`, `source`, `selection` (`offset` and `length`, both `-1` for files). |
| `--show=all\|changed\|none` | Which file names to print. |
| `--summary=line\|profile\|none` | `profile` is handed off (see below). `json` output has no summary and rejects `--summary=line`. |
| `--set-exit-if-changed` | Exit code 1 when any file changes. |
| `--language-version=<major.minor>\|latest` | Default: the package config around each file. Code below 3.7 uses the older short style. |
| `--enable-experiment=<name>[,<name>]` | May be repeated. |
| `--page-width=<n>`, `-l, --line-length=<n>` | Default: `formatter: page_width` in the nearest `analysis_options.yaml`, else 80. |
| `--trailing-commas=automate\|preserve` | Default: `formatter: trailing_commas`, else `automate`. |
| `-i, --indent=<n>` | Leading indentation in spaces. |
| `--follow-links` | Follow links to files and directories. |
| `--stdin-name=<path>` | Names the stdin source in errors and finds the package config and analysis options around it. |
| `--selection=<start>:<length>` | Stdin only. The selection is tracked through formatting; with `-o json` the result is in `selection`. Offsets count UTF-16 code units. |
| `-v, --verbose` | Only with `--help`. |
| `--version` | Prints the pinned dart_style version (`--verbose` adds the language versions). |

Reading from stdin (no paths) works as in `dart format`: output defaults to `show`,
`--output=write` is an error, and a terminal on stdin is a usage error.

Files are replaced atomically when possible. When a new file cannot take the place of the
old one (read-only directory, hard links, extended attributes or ACLs) the file is
rewritten in place, as `dart format` does, so links and metadata stay. A file that changes
while it is being formatted is not overwritten (exit code 65).

## When dartgo hands the run to `dart format`

dartgo only runs when it can guarantee the output of `dart format` byte for byte.
Otherwise it runs the real `dart format` with the original arguments, stdin, stdout and
stderr, prints one line on stderr (`dartgo: handing off to dart format: <reason>`), and
exits with the exit code of `dart format`. Nothing is written before the hand-off.

The run is handed off when:

- The Dart SDK is not one of the pinned ones. dartgo runs `dart --version` so wrappers and
  shims report the SDK they select. Starting a process is skipped when the answer is
  on disk: for a `dart` executable in an SDK's `bin/` it reads the SDK's `version` file,
  and for Flutter's `bin/dart` wrapper it reads the cached SDK's `version` file when the
  wrapper would not update that SDK first (the tool stamp matches the checkout's `HEAD`).
  It uses `$DARTGO_DART` if set. Otherwise it looks
  for the Dart executable under `$FLUTTER_ROOT/bin/cache/dart-sdk`, in `PATH`, and in
  `~/fvm/default/bin/dart`, in that order. If `dart` exists but its version cannot be
  read, the run is handed off. If `dart` resolves back to dartgo, the hand-off stops
  with an error. Without any `dart`, dartgo runs.
- `--summary=profile` is used with paths (it prints timings).
- Something in the configuration makes `dart format` crash with a stack trace: an
  `analysis_options.yaml` (or a file it includes) that is not valid YAML, and a
  `.dart_tool/package_config.json` that cannot be read.
- An analysis options file has a YAML directive that `dart format` warns about.
- stdin is not valid UTF-8, or `--selection` lies outside the text.
- A `--language-version` number is too large for a 64-bit integer.

Both styles of dart_style are ported: the tall style, and the short style for code below
language version 3.7. If the port of the short style crashes on a file, `dart format` formats
that file, or the whole run when it reads stdin.

## Known differences

- A file that is not valid UTF-8 is reported as `Hit a bug in the formatter when
  formatting <path>.` with the error text, but without the Dart stack trace that follows
  it in `dart format`. The exit code (65) and the other files are the same.
- A cyclic `include` in `analysis_options.yaml` never ends in `dart format`. dartgo prints
  a package resolution warning and uses the default options.
- `testdata/errors/cr_only.dart` (CR line endings only) is not idempotent in either tool:
  a second pass changes it or fails. `tool/format-idem.sh` only fails when the two tools
  disagree about a file.
- The time in the summary line differs from run to run.
- `--summary=profile`, an invalid analysis options file and the other hand-off cases cost
  the start of `dart format` (about 0.4 s).

## Cache

`dartgo format` maintains a persistent content-addressed cache of formatting outcomes
(`clean` / `dirty`), keyed by the file's source bytes, resolved
formatting options, pinned SDK/dart_style versions, and `dartgo` binary fingerprint.
When using the default cache directory (and the directory and index file are caller-owned
and not group/world-writable), it is paired with a racy-git-guarded stat index
(`format-stat-v1.bin`) that skips reading and hashing unchanged files on local POSIX
filesystems for `--output=none` and clean `--output=write` after validating read access.
The stat index is disabled when `DARTGO_FORMAT_CACHE` is set. Syntax and I/O errors are
never cached.

A run that changed nothing on disk (`--output=none`, or `--output=write` with every file
already formatted) is also recorded whole: its output, its exit code, and the metadata of
every file, directory and configuration file it depends on. An unchanged repeat only
compares that metadata and prints the record. This includes runs in which dart format
formatted some of the files, but not runs that were handed off whole. [analyze.md](analyze.md#cache) says what is
compared and when a run is not recorded. Setting `DARTGO_FORMAT_CACHE` turns records off.

| Environment variable | Effect |
| --- | --- |
| `DARTGO_NO_CACHE=1` (or `true`) | Disables reading and writing the format cache and the records. |
| `DARTGO_FORMAT_CACHE=<path>` | Overrides the cache file path (default: `$XDG_CACHE_HOME/dartgo/format-v1.bin` or `~/.cache/dartgo/format-v1.bin`). Existing non-cache files, symlinks, and non-regular files (such as FIFOs) are left untouched. |

## Checks

| Command | What it checks |
| --- | --- |
| `tool/conformance.sh format <root>...`, `format120` | Output of the Go formatter against dart_style on every file (page width 80 and 120). |
| `tool/format-short-conformance.sh <root>...` | The short style against `dart format` on every file at language versions 2.12, 3.0 and 3.6: bytes, error messages and exit status. |
| `tool/format-e2e.sh <package>...` | `dart format .` and `dartgo format .` on damaged copies: exit code, stdout, tree. |
| `tool/format-idem.sh <root>...` | A second pass changes the same files in both. |
| `tool/format-cli-parity.sh` | A table of invocations (every option, stdin, errors, links, read-only files, JSON, selection, config files, hand-offs) run against both tools: stdout, stderr, exit code and resulting files byte for byte. |
| `go test ./internal/format` | The dart_style fixtures: 3,177 for the tall style and 2,233 for the short style, 72 with selection markers compared in full. |
| `tool/yaml-conformance.sh` | The YAML reader against `package:yaml`. |

## Speed

See the numbers in the [README](../README.md#numbers). dartgo formats files on all cores; a
single large file is limited by one core. A run of one file or a stdin run costs about as
much as starting a Go program, a few milliseconds.
