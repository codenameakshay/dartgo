abstract class A {
  int get foo;
}
abstract class B {
  int foo();
}
abstract class C implements A, B {
  int foo() => 0;
}
