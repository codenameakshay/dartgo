class B extends A {}

class A {
  int foo(String a) => 0;
}

augment class B {
  foo(a) => 0;
}
