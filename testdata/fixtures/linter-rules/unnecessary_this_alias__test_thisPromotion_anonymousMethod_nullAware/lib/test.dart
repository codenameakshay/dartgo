extension on C? {
  void m() {
    var self = this;
    self?.{
      m();
    };
  }
}
class C {
  void m() {}
}
