// @dart = 3.10
m(void Function({int? p1, required int p2}) f) {}
f() {
  m(({final p1, required final p2}) {});
}
