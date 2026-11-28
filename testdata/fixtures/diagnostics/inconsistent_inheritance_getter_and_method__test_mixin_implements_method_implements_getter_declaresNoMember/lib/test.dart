abstract class A {
  int foo();
}
abstract class B {
  int get foo;
}
mixin M implements A, B {}
