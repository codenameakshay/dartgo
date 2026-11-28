class A {
  int a;
  A(this.a);
}

f(int b) {
  A(a: b) = A(1);
}
