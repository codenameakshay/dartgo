# dartgo analyze

`dartgo analyze` is a drop-in replacement for `flutter analyze`. It runs a Go port of the
Dart analyzer (parser, element model, type inference, flow analysis, constant evaluation,
diagnostics and lint rules) and prints the same output, on the same streams, with the same
exit code as `flutter analyze`. Replace `flutter analyze` with `dartgo analyze` in scripts
and CI; the arguments do not change.

It needs Dart 3.13.7 (Flutter 3.47.8 or 3.47.9), the SDK it was ported from and is checked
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
| `--pub`, `--no-pub` | Pub is on by default. `flutter pub get` runs when the package configuration is missing or older than the pubspec or lockfile, as in `flutter analyze`. |
| `--fatal-infos`, `--fatal-warnings` (and `--no-` forms) | Same defaults as `flutter analyze`: both on. |
| `--congratulate`, `--preamble`, `--current-package` (and `--no-` forms) | |
| `[path]` | One file or directory. |

Output on a terminal uses the same spinner, colors and line wrapping as `flutter analyze`.
Redirected output is byte for byte the same apart from the time in the last line.

## What it checks

- Every compile-time error and warning the analyzer reports, with `analysis_options.yaml`
  error processors (`errors:`), `exclude:`, `include:` chains, strict modes
  (`strict-casts`, `strict-inference`, `strict-raw-types`) and `// ignore:` comments.
- 244 of the SDK linter's 248 rules: all except four that only the Dart SDK's
  own packages use (`analyzer_element_model_tracking`, `analyzer_public_api`,
  `erase_dart_type_extension_types`, `remove_deprecations_in_breaking_version`). Removed
  rules get the analyzer's `removed_lint` warning.
- `pubspec.yaml` and `analysis_options.yaml` diagnostics, and Flutter's manifest checks.

Each part is compared with the SDK's own analyzer on the analyzer's and linter's test
suites: about 9,000 diagnostic fixtures, the resolution and element fixtures, and every
lint rule's fixtures (see Checks below).

## When dartgo hands the run to `flutter analyze`

When dartgo cannot promise the same result, it runs the real `flutter analyze` with the
original arguments, prints one line on stderr, and exits with Flutter's exit code:

```
dartgo analyze: handing off to flutter analyze: fix_data YAML is not ported yet
```

It hands off when:

- the Dart SDK is not 3.13.7;
- `analysis_options.yaml` enables one of the four unported lint rules (the line names it),
  new-style analyzer `plugins:`, language experiments, or Chrome OS manifest checks;
- the package has data-driven fixes (`lib/fix_data.yaml` or `lib/fix_data/`), which
  libraries such as go_router ship and apps rarely do;
- an option other than the ones above is used (`--watch`, `--write`, `--machine`, `-v`,
  `--suggestions` and others), or more than one path is given;
- Flutter would run `pub get` and `--pub` is on, or the manifest needs a check Flutter
  makes that is not ported;
- an internal error stops the analysis.

Legacy analyzer plugins such as `custom_lint` do not cause a hand-off: `flutter analyze`
does not print their diagnostics either.

## Known differences

- The time in `(ran in Xs)` differs.
- Interrupting a run with Ctrl-C exits with a different code than Flutter.
- dartgo keeps the whole program in memory while it analyzes, so on a large app it uses
  more memory than the analysis server (see the numbers in the README). Set `GOMEMLIMIT`
  to lower the soft limit (default 4,600 MiB).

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
