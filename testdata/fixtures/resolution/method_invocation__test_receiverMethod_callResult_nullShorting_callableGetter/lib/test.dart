class A {
  A make() => this;
  int Function(int) get callback => (value) => value;
}

void f(A? a) {
  a?.make().callback(0);
}
