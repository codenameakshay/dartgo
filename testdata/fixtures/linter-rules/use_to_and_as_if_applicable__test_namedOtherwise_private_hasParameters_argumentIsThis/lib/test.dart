class B {
  // ignore: unused_element
  A _foo(int a) {
    return A.from(this);
  }
}

class A {
  A.from(B _);
}
