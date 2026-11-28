abstract class A {
  int m();
}
abstract class B {
  String m();
}
mixin M implements A, B {}
