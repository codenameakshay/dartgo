class B {
  // ignore: unused_element
  A _asa() {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
