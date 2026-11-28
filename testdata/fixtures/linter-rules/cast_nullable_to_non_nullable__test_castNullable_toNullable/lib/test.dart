class A {}
class B extends A {}

void f(A? a) {
  a as B?;
}
