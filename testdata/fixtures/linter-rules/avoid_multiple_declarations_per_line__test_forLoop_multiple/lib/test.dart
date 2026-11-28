// See https://github.com/dart-lang/linter/issues/2543.
void f() {
  for (var i = 0, j = 0; i < 2 && j < 2; ++i, ++j) {}
}
