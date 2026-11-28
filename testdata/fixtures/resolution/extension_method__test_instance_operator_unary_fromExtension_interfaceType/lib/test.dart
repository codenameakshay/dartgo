class C {}
extension E on C {
  C operator -() => this;
}
f(C c) {
  -c;
}
