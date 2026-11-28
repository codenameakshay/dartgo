class B {
  A foo() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
