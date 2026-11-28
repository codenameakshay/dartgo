class C {}
extension E on C {
  void operator +(int i) {}
}
f(C c) {
  c + 2;
}
