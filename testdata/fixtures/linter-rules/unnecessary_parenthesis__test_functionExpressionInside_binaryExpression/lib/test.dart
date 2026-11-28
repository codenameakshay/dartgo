void f() {
  (() => '') + 1;
}
extension on Function {
  operator +(int x) {}
}
