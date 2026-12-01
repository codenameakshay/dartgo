import '' as p;
class A {
  set foo(int value) {}
}
class B extends A {
  B.foo();
}

/// [p.B.foo]
void f() {}
