void f(C c) {
  c.map(([int? p]) => p);
}
class C {
  void map(int? Function([int? p])) {}
}
