class C {
  bool get foo => true;
}

class D extends C {
  D() {
    assert(foo);
  }
}
