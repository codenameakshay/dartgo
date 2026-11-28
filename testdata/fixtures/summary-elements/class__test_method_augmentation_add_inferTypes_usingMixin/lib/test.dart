class B {
  foo(a) => 0;
}

mixin A {
  int foo(String a) => 0;
}

augment class B with A {}
