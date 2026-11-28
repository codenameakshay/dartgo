class A {}

extension E on A? {
  A? operator -() => this;
}

f(A? a) {
  -a;
}
