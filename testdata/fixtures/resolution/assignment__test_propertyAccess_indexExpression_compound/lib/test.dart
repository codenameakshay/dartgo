class A {
  B operator [](int index) => B();
}

class B {
  int get x => 0;
  set x(num _) {}
}

void f(A a) {
  a[0].x += 2;
}
