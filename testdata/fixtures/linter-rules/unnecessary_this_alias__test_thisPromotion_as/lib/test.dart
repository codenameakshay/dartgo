class C {
  void m() {
    var self = this;
    (self as D).foo();
  }
}
class D extends C {
  void foo() {}
}
