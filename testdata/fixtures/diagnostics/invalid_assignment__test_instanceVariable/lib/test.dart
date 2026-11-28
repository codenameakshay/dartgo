class A {
  int x = 7;
}
f(y) {
  A a = A();
  if (y is String) {
    a.x = y;
  }
}
