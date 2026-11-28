class A {
  int get foo => 0;
}
augment class A {
  augment A.foo();
}
