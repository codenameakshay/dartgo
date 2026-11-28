int? m() => null;

class C {
  C() {
    assert(m() != null);
  }
}
