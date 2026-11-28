class C {}
extension E on C {
  C operator +(int i) => this;
}
f(C c) {
  c += 2;
}
