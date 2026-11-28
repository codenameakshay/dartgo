mixin A {
  void foo() {}
}

class B {
  set foo(int _) {}
}

abstract class C with A implements B {}
