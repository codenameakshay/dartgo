void f(C c) {
  c.map(({e}) => e?.isEven);
}
class C {
  void map(void Function({int? e})) {}
}
