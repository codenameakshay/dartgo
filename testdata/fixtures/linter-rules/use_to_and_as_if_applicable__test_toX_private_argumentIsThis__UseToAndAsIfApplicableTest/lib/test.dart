class B {
  // ignore: unused_element
  A _toA() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
