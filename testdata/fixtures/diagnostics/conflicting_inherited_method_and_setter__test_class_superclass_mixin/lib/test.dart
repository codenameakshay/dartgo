class A {
  void foo() {}
}

mixin B {
  set foo(int _) {}
}

abstract class C extends A with B {}
