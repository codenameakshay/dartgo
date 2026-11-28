abstract class A {
  void m();
}
abstract class B {
  void m(int y);
}
mixin M implements A, B {}
