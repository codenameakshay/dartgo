class B {
  A asa() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
