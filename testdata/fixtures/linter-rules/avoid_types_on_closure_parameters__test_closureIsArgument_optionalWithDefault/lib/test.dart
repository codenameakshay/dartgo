void f(C c) {
  c.map(({e = 7}) => e?.isEven);
}
class C {
  void map(void Function({int? e})) {}
}
