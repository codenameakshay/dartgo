class C {
  int y = 0;
}

class A {
  C get x => C();
}

class B extends A {
  void f() {
    super.x.y += 1;
  }
}
