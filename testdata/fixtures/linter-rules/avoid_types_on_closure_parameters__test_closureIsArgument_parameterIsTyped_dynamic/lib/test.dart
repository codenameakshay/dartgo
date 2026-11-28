void f(C c) {
  c.map((dynamic p) => p);
}
class C {
  void map(int Function(dynamic p)) {}
}
