class A {}
class B extends A {}
class C extends A {}

void f(B? x) {
  x ??= C();
}
