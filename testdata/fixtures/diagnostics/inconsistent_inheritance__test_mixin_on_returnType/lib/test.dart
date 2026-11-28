abstract class A {
  int m();
}
abstract class B {
  String m();
}
mixin M on A, B {}
