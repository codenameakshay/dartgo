class A {
  int foo() => 0;
}

class B {
  String foo() => '';
}

augment class B extends A {}
