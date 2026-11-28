abstract class A {
  int foo();
}
abstract class B {
  int get foo;
}
abstract class C implements A, B {}
