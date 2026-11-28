abstract class A {
  int get foo;
}
abstract class B {
  int foo();
}
mixin M on A implements B {
  int get foo => 0;
}
