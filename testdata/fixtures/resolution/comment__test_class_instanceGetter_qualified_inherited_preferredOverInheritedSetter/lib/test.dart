class A {
  int get foo => 0;
  set foo(int value) {}
}
class B extends A {}

/// [B.foo]
void f() {}
