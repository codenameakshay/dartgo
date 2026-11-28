class A {}

extension E on A {
  A operator -() => this;
}

m(A? x) {
  -x;
}
