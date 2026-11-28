abstract class A {
  int foo();
}

abstract class B {
  String foo();
}

enum E implements A, B {v}
