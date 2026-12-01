class C {
  void m() {
    Object self = this;
    if (self is D) {}
  }
}
class D extends C {}
