class B {
  A toList() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
