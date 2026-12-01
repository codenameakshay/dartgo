abstract class A {
  int foo();
}

abstract class B implements A {
  foo();
  augment int foo();
}
