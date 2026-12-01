class C {
  void m(C other) {
    var self = other;
    if (self is D) {}
  }
}
class D extends C {}
