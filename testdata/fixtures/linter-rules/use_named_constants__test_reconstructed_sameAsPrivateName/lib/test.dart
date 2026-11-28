void f() {
  const A(1);
}
class A {
  const A(int value);
  // ignore: unused_field
  static const _zero = A(0);
}
