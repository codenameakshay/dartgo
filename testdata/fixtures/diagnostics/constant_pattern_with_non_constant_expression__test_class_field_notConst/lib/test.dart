class A {
  static final a = 0;
}

void f(x) {
  if (x case A.a) {}
}
