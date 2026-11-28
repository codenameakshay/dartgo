class C {
  int? get f => null;
}

class D extends C {
  D() {
    assert(f != null);
  }
}
