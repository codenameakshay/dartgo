import '' as p;
class A {
  int get foo => 0;
}
class B extends A {
  set foo(int value) {}
}

/// [p.B.foo]
void f() {}
