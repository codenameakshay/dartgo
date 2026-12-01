class C {
  void m() {
    var self = this;
    if (self case D _) {}
  }
}
class D extends C {}
