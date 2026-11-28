class A {
  operator +(int p) {}
}
f(A a) {
  a + '0';
}