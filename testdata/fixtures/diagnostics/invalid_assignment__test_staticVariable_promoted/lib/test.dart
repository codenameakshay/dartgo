class A {
  static int x = 7;
}
f(y) {
  if (y is String) {
    A.x = y;
  }
}
