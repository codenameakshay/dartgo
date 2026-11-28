extension type E(Error e) implements Object {}
void f() {
  try {} on E catch (_) {}
}
