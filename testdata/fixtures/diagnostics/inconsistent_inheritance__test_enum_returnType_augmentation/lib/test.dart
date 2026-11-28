abstract class A {
  int foo();
}

abstract class B {
  String foo();
}

enum E implements A {v}

augment enum E implements B {}
