abstract class A {
  int get foo;
}
abstract class B {
  int foo();
}
mixin M implements A, B {}
