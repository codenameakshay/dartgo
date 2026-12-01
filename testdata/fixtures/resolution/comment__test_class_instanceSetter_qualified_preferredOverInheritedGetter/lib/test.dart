class A {
  int get foo => 0;
}
class B extends A {
  set foo(int value) {}
}

/// [B.foo]
void f() {}
