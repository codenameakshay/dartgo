void f() {
  A.zero;
}
class A {
  const A(int value);
  static const zero = A(0);
}
