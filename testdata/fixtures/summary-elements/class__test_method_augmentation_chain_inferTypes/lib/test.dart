class B extends A {
  foo(a) => 0;
}

class A {
  int foo(String a) => 0;
}

augment class B {
  augment foo(a) => 0;
}
