class C {}
extension E on C {
  void operator [](int index) {}
}
f(C c) {
  c[2];
}
