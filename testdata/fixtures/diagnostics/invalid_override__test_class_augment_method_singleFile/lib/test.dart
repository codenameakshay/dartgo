class A {
  int foo() => 0;
}

class B extends A {}

augment class B {
  String foo() => '';
}
