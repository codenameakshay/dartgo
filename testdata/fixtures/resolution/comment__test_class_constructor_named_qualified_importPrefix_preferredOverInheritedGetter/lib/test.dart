import '' as p;
class A {
  int get foo => 0;
}
class B extends A {
  B.foo();
}

/// [p.B.foo]
void f() {}
