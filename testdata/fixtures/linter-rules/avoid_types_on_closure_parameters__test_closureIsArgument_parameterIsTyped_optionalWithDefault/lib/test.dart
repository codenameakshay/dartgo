void f(C c) {
  c.map(([int p = 0]) => p);
}
class C {
  void map(int? Function([int p])) {}
}
