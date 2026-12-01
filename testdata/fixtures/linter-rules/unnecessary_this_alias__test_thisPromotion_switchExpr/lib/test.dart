class C {
  void m(C self) {
    var x = this;
    var y = switch (x) {
      D _ => 1,
      _ => 2,
    };
  }
}
class D extends C {}
