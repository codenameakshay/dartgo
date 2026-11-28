class B {
  A asOther() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
