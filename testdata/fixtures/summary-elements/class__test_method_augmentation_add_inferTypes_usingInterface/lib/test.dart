class B {
  foo(a) => 0;
}

class A {
  int foo(String a) => 0;
}

augment class B implements A {}
