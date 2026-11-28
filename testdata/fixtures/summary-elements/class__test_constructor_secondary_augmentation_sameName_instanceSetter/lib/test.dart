class A {
  set foo(int _) {}
}
augment class A {
  augment A.foo();
}
