class B {
  A toA() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
