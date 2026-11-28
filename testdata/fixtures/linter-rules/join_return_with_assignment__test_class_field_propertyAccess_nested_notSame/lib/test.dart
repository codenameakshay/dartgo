class A {
  int f = 0;
}

class B {
  A a = A();
}

int f(B b1, B b2) {
  b1.a.f = 0;
  return b2.a.f;
}
