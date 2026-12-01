class A {
  B get x => B();
}

class B {
  set y(int _) {}
}

void f(A a) {
  (a).x.y = 0;
}
