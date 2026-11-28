// @dart = 3.10
m(void Function(int, [int?]) f) {}
f() {
  m((var p1, [var p2]) {});
}
