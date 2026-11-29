# SDK fixture names preserve casing such as whereType; rule codes do not.
lint_fixtures() {
  find testdata/fixtures/linter-rules -mindepth 1 -maxdepth 1 -type d -iname "${1}__*" | LC_ALL=C sort
}

lint_oracle_stale() {
  [ ! -f "$2" ] || [ -n "$(find "$1" testdata/fixtures/_packages -newer "$2" -print -quit)" ]
}
