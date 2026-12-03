# dartgo analyze

`dartgo analyze` is a drop-in replacement for `flutter analyze`. It runs a Go port of the
Dart analyzer (parser, element model, type inference, flow analysis, constant evaluation,
diagnostics and lint rules) and prints the same output, on the same streams, with the same
exit code as `flutter analyze`. Replace `flutter analyze` with `dartgo analyze` in scripts
and CI; the arguments do not change.

It needs Dart 3.14.0 (Flutter 3.50.1), the SDK it was ported from and is checked
against.
With any other SDK it hands the run to `flutter analyze`.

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

- the Dart SDK is not 3.14.0;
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
