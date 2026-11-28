extension type E(ArgumentError e) implements Object {}
void f() {
  try {} on E catch (_) {}
}
