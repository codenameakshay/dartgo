class A {
  void foo() {}
}
class B extends A {
  B.foo();
}

/// [B.foo]
void f() {}
