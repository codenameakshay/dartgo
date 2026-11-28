class A {}
class B extends A {
  operator +(B b) {}
}
f(a) {
  if (a is A) {
    a + 1;
  }
}
