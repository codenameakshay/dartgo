class C {
  void m() {
    var self = this;
    if (self is D) {}
    self = C();
  }
}
class D extends C {}
