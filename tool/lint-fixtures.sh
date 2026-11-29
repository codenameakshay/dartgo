# SDK fixture names preserve casing such as whereType; rule codes do not.
lint_fixtures() {
  find testdata/fixtures/linter-rules -mindepth 1 -maxdepth 1 -type d -iname "${1}__*" | LC_ALL=C sort
}
