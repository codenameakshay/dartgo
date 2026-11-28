class A {
  int foo() => 0;
}

class B {
  String foo() => '';
}

augment class B implements A {}
