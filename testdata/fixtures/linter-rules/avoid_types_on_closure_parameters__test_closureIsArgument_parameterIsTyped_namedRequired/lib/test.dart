void f(C c) {
  c.map(({required int p}) => p);
}
class C {
  void map(int Function({required int p})) {}
}
