# YAML diagnostics fixtures

`tool/yamldiags-gate.sh` compares these packages with the Dart analysis
server's validation routines. The gate uses final-mode output, so it checks
paths, locations, severities, messages, corrections, and sort order.

The `pub_*` and `options_*` cases come from the SDK's
`pkg/analyzer/test/src/pubspec/diagnostics` and
`analysis_options/analysis_options_parser_test.dart`. File paths are local
to each fixture. The lint-conflict cases use production lint names in place of
the SDK test's synthetic rules. Additional cases cover UTF-16 columns,
YAML-only contexts, exclusions, and severity processors.

`missing_dependency` is tested by a separate SDK validator that the analysis
server does not call through `validatePubspec`. The SDK test for the proposed
`strict-raw-types` deprecation is skipped upstream. No production rule in this
SDK has a replacement, so the two replacement diagnostics cannot be exercised
through the production registry.
