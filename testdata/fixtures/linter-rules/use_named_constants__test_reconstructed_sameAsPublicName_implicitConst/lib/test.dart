void f() {
  const a = A(0);
}
class A {
  const A(int value);
  static const zero = A(0);
}
