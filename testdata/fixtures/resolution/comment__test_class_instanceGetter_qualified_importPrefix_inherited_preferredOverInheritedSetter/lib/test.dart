import '' as p;
class A {
  int get foo => 0;
  set foo(int value) {}
}
class B extends A {}

/// [p.B.foo]
void f() {}
