class A {
  void foo(String _) {}
}

abstract interface class I {
  int get foo => 1;
}

abstract class C extends A implements I {}

augment abstract class C {}
