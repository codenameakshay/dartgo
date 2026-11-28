// @dart=3.12
class A {
  A(void f(int p));
}
class B extends A {
  B(void super.f(final p));
}
