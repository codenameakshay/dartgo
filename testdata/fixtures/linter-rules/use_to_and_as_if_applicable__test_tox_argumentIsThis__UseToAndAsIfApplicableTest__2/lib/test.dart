class B {
  A toa() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
