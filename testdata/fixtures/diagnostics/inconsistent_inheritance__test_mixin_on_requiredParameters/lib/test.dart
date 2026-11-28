abstract class A {
  void m();
}
abstract class B {
  void m(int y);
}
mixin M on A, B {}
