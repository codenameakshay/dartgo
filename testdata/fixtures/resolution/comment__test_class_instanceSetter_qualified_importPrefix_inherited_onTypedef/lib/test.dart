import '' as p;
class A {
  set foo(int value) {}
}
class B extends A {}
typedef C = B;

/// [p.C.foo]
void f() {}
