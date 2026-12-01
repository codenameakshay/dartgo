class A {
  set foo(int value) {}
}
class B extends A {}
typedef C = B;

/// [C.foo]
void f() {}
