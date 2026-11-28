class A {
  void foo(String _) {}
}

abstract interface class I {
  int get foo => 1;
}

class C extends A implements I {}

augment class C {
  void foo(String _) {}
}
