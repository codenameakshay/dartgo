class A {
  set foo(int value) {}
}
class B extends A {
  B.foo();
}

/// [B.foo]
void f() {}
