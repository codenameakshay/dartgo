class A {
  int foo = 0;
}

abstract class I {
  void foo();
}

extension type E(Object it) implements A, I {}
