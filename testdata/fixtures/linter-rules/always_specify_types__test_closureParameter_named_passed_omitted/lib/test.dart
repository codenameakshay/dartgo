m(void Function({int? p1, required int p2}) f) {}
f() {
  m(({p1, required p2}) {});
}
