class A {}

extension E on A {
  A operator +(int _) => this;
}

m(A? x) {
  x++;
}
