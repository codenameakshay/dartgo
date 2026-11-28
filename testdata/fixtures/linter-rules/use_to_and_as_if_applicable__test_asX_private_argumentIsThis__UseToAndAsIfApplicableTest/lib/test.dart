class B {
  // ignore: unused_element
  A _asA() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
