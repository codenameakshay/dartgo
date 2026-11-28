void f(C c) {
  c.d != null ? c.d : 7;
}
class C {
  int? get d => 7;
}
