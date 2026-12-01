// @dart=3.13
class C {
  void m() {
    var self = this;
    if (self is D) {}
  }
}
class D extends C {}
