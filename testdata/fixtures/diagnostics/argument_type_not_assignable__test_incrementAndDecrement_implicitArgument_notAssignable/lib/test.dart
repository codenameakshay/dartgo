class A {
  A operator +(String p) => this;
  A operator -(String p) => this;
}

void f(A a) {
  ++a;
  --a;
  a++;
  a--;
}
