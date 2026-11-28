class A {
  B operator+(_) => new B();
}

class B {}

f(A a) {
  a++;
}
