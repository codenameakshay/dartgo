class A {
  A.foo();
}

augment class A {
  augment int get foo => 0;
}
