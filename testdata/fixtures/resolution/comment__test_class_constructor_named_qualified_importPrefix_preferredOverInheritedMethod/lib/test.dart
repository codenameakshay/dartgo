import '' as p;
class A {
  void foo() {}
}
class B extends A {
  B.foo();
}

/// [p.B.foo]
void f() {}
