class A {
  A operator +(String other) => this;
}

void f(A a) {
  a + ' ';
}
