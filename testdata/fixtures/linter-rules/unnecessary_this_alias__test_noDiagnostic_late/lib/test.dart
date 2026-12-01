class C {
  void m() {
    late var self = this;
    if (self is D) {}
  }
}
class D extends C {}
