// @dart = 3.10
m(void Function(int, [int?]) f) {}
f() {
  m((final p1, [final p2]) {});
}
