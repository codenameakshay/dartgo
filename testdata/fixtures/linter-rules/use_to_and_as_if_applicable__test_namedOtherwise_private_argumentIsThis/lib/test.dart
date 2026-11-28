class B {
  // ignore: unused_element
  A _foo() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
