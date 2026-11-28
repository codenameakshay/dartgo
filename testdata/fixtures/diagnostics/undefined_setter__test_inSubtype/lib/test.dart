class A {}
class B extends A {
  set b(x) {}
}
f(a) {
  if (a is A) {
    a.b = 0;
  }
}
