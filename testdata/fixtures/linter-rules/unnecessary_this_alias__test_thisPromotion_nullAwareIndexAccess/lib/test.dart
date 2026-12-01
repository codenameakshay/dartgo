extension on C? {
  void m() {
    var self = this;
    self?[0];
  }
}
class C {
  operator [](int index) {}
}
