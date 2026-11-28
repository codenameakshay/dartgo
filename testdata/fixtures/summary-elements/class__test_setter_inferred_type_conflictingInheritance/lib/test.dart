class A {
  int t;
}

class B extends A {
  double t;
}

class C extends A implements B {}

class D extends C {
  void set t(p) {}
}
