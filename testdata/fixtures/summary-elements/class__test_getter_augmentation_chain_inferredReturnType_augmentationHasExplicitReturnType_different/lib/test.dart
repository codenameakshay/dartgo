abstract class A {
  int get foo;
}

abstract class B implements A {
  get foo;
  augment String get foo;
}
