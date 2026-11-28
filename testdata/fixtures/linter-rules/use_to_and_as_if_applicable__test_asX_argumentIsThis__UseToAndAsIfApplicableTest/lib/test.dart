class B {
  A asA() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
