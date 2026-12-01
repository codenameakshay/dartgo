class A {
  int get foo => 0;
}
class B extends A {
  B.foo();
}

/// [B.foo]
void f() {}
