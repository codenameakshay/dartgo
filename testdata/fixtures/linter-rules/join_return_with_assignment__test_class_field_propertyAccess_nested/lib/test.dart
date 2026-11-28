class A {
  int f = 0;
}

class B {
  A a = A();
}

int f(B b) {
  b.a.f = 0;
  return b.a.f;
}
