class A {
  static const foo = 0;
}

void f(x) {
  if (x case A.foo) {}
}
